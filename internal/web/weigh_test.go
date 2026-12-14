package web

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"openscale/internal/domain"
	"openscale/internal/station"
)

// weighRequestBody is the EXACT body the screen sends on a single product tap
// (§16.3). Replaying it verbatim is what makes the double-tap assertion mean
// something: a test that sent a different body twice would be testing its own helper.
const weighRequestBody = `{"product_id":"4412","seen_weight_g":1236,"key":"01J9F2ABC"}`

// TestWeighingEndToEnd is the test that is worth all the others (§16.3).
//
// It proves that one tap yields one label, that WHAT IS PRINTED IS WHAT WAS DISPLAYED,
// and that a repeated idempotency key prints nothing more. No scale, no printer, no
// network, no browser and no sleep.
func TestWeighingEndToEnd(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)

	response := b.post("/api/v1/weigh", weighRequestBody)
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("POST /api/v1/weigh = %d, attendu 202 : %s",
			response.StatusCode, body(t, response))
	}
	ack := decode[ackDTO](t, response)
	if !ack.Accepted || ack.JobID == "" {
		t.Fatalf("accusé = %+v, attendu une acceptation avec un identifiant de travail", ack)
	}
	b.awaitPrint()

	printed := b.printer.Jobs()
	if len(printed) != 1 {
		t.Fatalf("%d travaux d'impression, attendu 1", len(printed))
	}
	if got := string(printed[0].Label.Barcode); got != garlicBarcode {
		t.Fatalf("code-barres imprimé = %q, attendu %q", got, garlicBarcode)
	}

	shown := b.awaitState(func(s stateDTO) bool { return s.LastLabel != nil })
	if shown.LastLabel.Barcode != garlicBarcode {
		t.Fatalf("AFFICHÉ (%q) diffère de IMPRIMÉ (%q)",
			shown.LastLabel.Barcode, printed[0].Label.Barcode)
	}
	// A6: half-up rounding, on the reference vector of §18.
	amounts := amountsOf(shown.LastLabel)
	if amounts["MEMBER"] != "5,92" || amounts["SOLIDARITY"] != "6,58" {
		t.Fatalf("montants = %v, attendu MEMBER 5,92 et SOLIDARITY 6,58", amounts)
	}

	// Double tap: the SAME key, no second label.
	second := b.post("/api/v1/weigh", weighRequestBody)
	if second.StatusCode != http.StatusAccepted {
		t.Fatalf("second POST = %d, attendu 202", second.StatusCode)
	}
	if replayed := decode[ackDTO](t, second); replayed != ack {
		t.Fatalf("le second accusé (%+v) diffère du premier (%+v) : ce n'est plus un rejeu",
			replayed, ack)
	}
	if n := len(b.printer.Jobs()); n != 1 {
		t.Fatalf("%d travaux d'impression, attendu 1", n)
	}
}

// TestTheSameKeyTwiceYieldsOneJobAndTwoIdenticalAnswers is failure test 15, stated as
// the mission states it: same key twice, one job, two identical 202.
//
// The two answers being IDENTICAL is the part that matters. A second answer that
// merely said « already done » would force the front end to have a second code path
// for a case it cannot tell apart from the first — a retry after a lost response looks
// exactly like a double tap from where the browser sits.
func TestTheSameKeyTwiceYieldsOneJobAndTwoIdenticalAnswers(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)

	first := decodeStatus[ackDTO](t, b.post("/api/v1/weigh", weighRequestBody), http.StatusAccepted)
	b.awaitPrint()
	second := decodeStatus[ackDTO](t, b.post("/api/v1/weigh", weighRequestBody), http.StatusAccepted)

	if first != second {
		t.Fatalf("réponses différentes : %+v puis %+v", first, second)
	}
	if n := len(b.printer.Jobs()); n != 1 {
		t.Fatalf("%d étiquettes pour une clé rejouée, attendu 1", n)
	}
}

// TestAProductTheCatalogDoesNotOfferIsRefusedInFrench: the command was understood, so
// it is not a 4xx; it was refused, so it is not a 202.
func TestAProductTheCatalogDoesNotOfferIsRefusedInFrench(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)

	response := b.post("/api/v1/weigh", `{"product_id":"9999","seen_weight_g":1236,"key":"k1"}`)
	ack := decodeStatus[ackDTO](t, response, http.StatusOK)
	if ack.Accepted {
		t.Fatal("un produit absent du catalogue a été accepté")
	}
	if ack.Code != domain.CodeProductWithdrawn || ack.Message == "" {
		t.Fatalf("refus = %+v, attendu le code %s et un message français",
			ack, domain.CodeProductWithdrawn)
	}
}

// TestAWeighWithoutAProductIsARequestError separates the two refusals: a body that
// names no product is malformed, and that is a 400 the front end must fix, not a
// business answer a customer reads.
func TestAWeighWithoutAProductIsARequestError(t *testing.T) {
	b := newBench(t)
	for _, sent := range []string{`{}`, `{"key":"k"}`, `pas du json`, `{"inconnu":1}`} {
		response := b.post("/api/v1/weigh", sent)
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("POST %s = %d, attendu 400", sent, response.StatusCode)
		}
		response.Body.Close()
	}
}

// TestAManualWeightPrintsOnceAndReplaysExactly covers the one route of §14.5 that
// carries two events.
//
// The screen sends ONE request with manual_weight_g; the handler taps the tile and
// confirms the mass. Replaying the request must print nothing more — which is what the
// derived key buys, and what a shared key would break.
func TestAManualWeightPrintsOnceAndReplaysExactly(t *testing.T) {
	b := newBench(t, func(o *benchOptions) {
		o.config = func(cfg *domain.Config) {
			cfg.Scale.Present = false
			cfg.Scale.ManualEntryAllowed = true
		}
	})
	// A station with no scale rests in ManualMode, which it reaches on a tick.
	b.advance(200 * time.Millisecond)

	const request = `{"product_id":"4412","manual_weight_g":1236,"key":"01J9MANUAL"}`
	first := decodeStatus[ackDTO](t, b.post("/api/v1/weigh", request), http.StatusAccepted)
	b.awaitPrint()
	if n := len(b.printer.Jobs()); n != 1 {
		t.Fatalf("%d étiquettes, attendu 1", n)
	}

	second := decodeStatus[ackDTO](t, b.post("/api/v1/weigh", request), http.StatusAccepted)
	if first != second {
		t.Fatalf("le rejeu répond %+v au lieu de %+v", second, first)
	}
	if n := len(b.printer.Jobs()); n != 1 {
		t.Fatalf("%d étiquettes après rejeu, attendu 1", n)
	}
}

// TestCancelAndDismissAnswerFromEveryState: two routes, one line each, and the reason
// they exist is that a screen must always have a way out.
func TestCancelAndDismissAnswerFromEveryState(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)

	if response := b.post("/api/v1/cancel", `{}`); response.StatusCode != http.StatusAccepted {
		t.Fatalf("POST /api/v1/cancel = %d, attendu 202", response.StatusCode)
	}
	// Dismiss outside a fault is a no-op the machine ignores, and the end-of-cycle
	// safety net is what still answers it: 200 and a French sentence, never a hang.
	response := b.post("/api/v1/dismiss", `{}`)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/v1/dismiss = %d, attendu 200", response.StatusCode)
	}
	if ack := decode[ackDTO](t, response); ack.Message == "" {
		t.Fatal("un acquittement sans objet ne dit rien à l'écran")
	}
}

// TestReprintIsRefusedWhenThereIsNothingToReprint.
func TestReprintIsRefusedWhenThereIsNothingToReprint(t *testing.T) {
	b := newBench(t)
	ack := decodeStatus[ackDTO](t, b.post("/api/v1/reprint", `{"job_id":"","key":"r1"}`),
		http.StatusOK)
	if ack.Accepted {
		t.Fatal("une réimpression sans étiquette a été acceptée")
	}
}

// TestABrowserErrorReachesTheTechnicalJournal: ERR-UI-01 is what turns « l'écran est
// figé » into a line somebody can read afterwards.
func TestABrowserErrorReachesTheTechnicalJournal(t *testing.T) {
	b := newBench(t)
	response := b.post("/api/v1/ui/error", `{"message":"TypeError","stack":"at f (app.js:1)"}`)
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("POST /api/v1/ui/error = %d, attendu 202", response.StatusCode)
	}
	response.Body.Close()
	if !b.technical.has("ERR-UI-01") {
		t.Fatal("l'erreur du navigateur n'a pas été journalisée")
	}
}

// TestALayoutNoticeIsNotJournalledAsACrash: a browser notice is not an exception, and
// the journal is where the difference has to show.
//
// MEASURED 01/08/2026 on the pilot station. A grid whose measure-then-style cycle does
// not settle makes the browser say « ResizeObserver loop completed with undelivered
// notifications » — through the SAME window event an exception arrives by. The client
// screen now tells the two apart and no longer reloads on the notice, but it kept
// reporting it here as « Erreur JavaScript dans l'écran client », at error level, once
// per page load.
//
// That line is a lie twice over: it is not an error, and there is no JavaScript of ours
// behind it. It lands in the diagnostic file a volunteer sends to support, and this
// repository already knows what a red line on a healthy station costs — one learns to
// ignore red.
func TestALayoutNoticeIsNotJournalledAsACrash(t *testing.T) {
	b := newBench(t)

	response := b.post("/api/v1/ui/layout-notice",
		`{"message":"ResizeObserver loop completed with undelivered notifications."}`)
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("POST /api/v1/ui/layout-notice = %d, attendu 202", response.StatusCode)
	}
	response.Body.Close()

	line, ok := b.technical.saying("grille")
	if !ok {
		t.Fatal("l'avertissement de mise en page n'a pas été journalisé")
	}
	if line.Level != domain.LevelWarn {
		t.Errorf("niveau %q, attendu %q : un avertissement du navigateur n'est pas une panne",
			line.Level, domain.LevelWarn)
	}
	if line.Code != "ERR-UI-02" {
		t.Errorf("code %q, attendu ERR-UI-02", line.Code)
	}
	if strings.Contains(line.Message, "Erreur JavaScript") {
		t.Errorf("message %q : il annonce une exception là où il n'y en a pas", line.Message)
	}
	if !strings.Contains(line.Detail, "ResizeObserver") {
		t.Errorf("détail %q : ce que le navigateur a dit est la seule piste, il se conserve",
			line.Detail)
	}
	if b.technical.has("ERR-UI-01") {
		t.Error("l'avertissement a été journalisé comme une exception de l'écran client")
	}
}

// TestCommandsAreRefusedOnceTheStationStops.
func TestCommandsAreRefusedOnceTheStationStops(t *testing.T) {
	b := newBench(t)
	b.station.Stop()

	response := b.post("/api/v1/weigh", weighRequestBody)
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("POST après l'arrêt = %d, attendu 503", response.StatusCode)
	}
}

// TestTareUpdatesDisplayedNetWeightAndPrintsNetLabel covers issue #80 end-to-end:
// validating a 14 g tare with 52 g on the plate updates the published state to
// net 38 g (0,038 kg) / tare 14 g, prints the net weight on the label, resets when
// the container leaves the plate, and clears back to 0 g when zero is submitted.
func TestTareUpdatesDisplayedNetWeightAndPrintsNetLabel(t *testing.T) {
	b := newBench(t)
	b.feed(52, 2)

	ack := decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":14}`), http.StatusAccepted)
	if !ack.Accepted {
		t.Fatalf("POST /api/v1/tare refusé : %+v", ack)
	}
	if ack.State != "weight_present" && ack.State != "weight_stable" {
		t.Fatalf("état après tare = %q, attendu weight_present ou weight_stable", ack.State)
	}

	shown := b.awaitState(func(s stateDTO) bool { return s.Weight.TareG == 14 })
	if shown.Weight.GrossG != 52 || shown.Weight.NetG != 38 || shown.Weight.NetText != "0,038" {
		t.Fatalf("poids publié = %+v, attendu brut 52, tare 14, net 38 (0,038)", shown.Weight)
	}
	if shown.State != "weight_present" && shown.State != "weight_stable" {
		t.Fatalf("état publié = %q, attendu weight_present ou weight_stable", shown.State)
	}

	decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","tare_g":14,"seen_weight_g":52,"key":"01J9TARE01"}`),
		http.StatusAccepted)
	b.awaitPrint()

	printed := b.printer.Jobs()
	if len(printed) != 1 {
		t.Fatalf("%d étiquettes imprimées, attendu 1", len(printed))
	}
	label := printed[0].Label
	if label.GrossWeight != 52 || label.Tare != 14 || label.NetWeight != 38 {
		t.Fatalf("étiquette = brut %d tare %d net %d, attendu 52/14/38",
			label.GrossWeight, label.Tare, label.NetWeight)
	}
	if got := string(label.Barcode); len(got) != 13 || got[7:12] != "00038" {
		t.Fatalf("code-barres = %q, charge utile attendue 00038", got)
	}

	// Lifting the container resets the tare for the next customer.
	b.feed(0, 2)
	reset := b.awaitState(func(s stateDTO) bool { return s.State == "idle" })
	if reset.Weight.TareG != 0 {
		t.Fatalf("tare conservée après retrait du contenant : %d g", reset.Weight.TareG)
	}

	// Clearing the tare explicitly via tare_g = 0 updates the net weight back to gross.
	b.feed(52, 2)
	decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":14}`), http.StatusAccepted)
	b.awaitState(func(s stateDTO) bool { return s.Weight.TareG == 14 })
	decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":0}`), http.StatusAccepted)
	cleared := b.awaitState(func(s stateDTO) bool { return s.Weight.TareG == 0 })
	if cleared.Weight.NetG != 52 || cleared.Weight.NetText != "0,052" {
		t.Fatalf("poids après remise à zéro de la tare = %+v, attendu net 52 (0,052)", cleared.Weight)
	}
}

// TestTareRejectsMalformedInputAndRefusesUnavailableStates checks input validation,
// repeated POST /api/v1/tare calls, and refusal when the scale is lost.
func TestTareRejectsMalformedInputAndRefusesUnavailableStates(t *testing.T) {
	b := newBench(t)
	for _, sent := range []string{`{"tare_g":-1}`, `pas du json`, `{"inconnu":1}`} {
		response := b.post("/api/v1/tare", sent)
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("POST /api/v1/tare %s = %d, attendu 400", sent, response.StatusCode)
		}
		response.Body.Close()
	}

	b.feed(52, 2)
	first := decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":14}`), http.StatusAccepted)
	second := decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":14}`), http.StatusAccepted)
	if !first.Accepted || !second.Accepted || second.State == "entering_tare" {
		t.Fatalf("appels répétés = %+v puis %+v", first, second)
	}

	b.scale.Disconnect(errors.New("câble débranché"))
	b.awaitState(func(s stateDTO) bool { return s.State == "scale_lost" })

	refused := decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":10}`), http.StatusOK)
	if refused.Accepted {
		t.Fatalf("tare acceptée dans l'état scale_lost : %+v", refused)
	}
}

// TestReweighFromSucceededWithoutLiftingTheBag verifies ADR-066 over HTTP: taps
// during ReweighCooldown are refused with 200, while taps and tare adjustments
// after ReweighCooldown succeed without dropping the weight to zero.
func TestReweighFromSucceededWithoutLiftingTheBag(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)

	decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","seen_weight_g":1236,"key":"01J9FIRST"}`),
		http.StatusAccepted)
	b.awaitPrint()
	b.awaitState(func(s stateDTO) bool { return s.State == "succeeded" })

	// Inside ReweighCooldown: HTTP 200, accepted: false, still 1 printed label.
	early := decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","seen_weight_g":1236,"key":"01J9EARLY"}`),
		http.StatusOK)
	if early.Accepted {
		t.Fatalf("re-pesée acceptée pendant l'anti-rebond : %+v", early)
	}
	if n := len(b.printer.Jobs()); n != 1 {
		t.Fatalf("%d étiquettes pendant l'anti-rebond, attendu 1", n)
	}

	// Past ReweighCooldown with a fresh measurement and no zero reading in between.
	b.advance(domain.ReweighCooldown)
	b.feed(1236, 2)
	again := decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","seen_weight_g":1236,"key":"01J9AGAIN"}`),
		http.StatusAccepted)
	if !again.Accepted {
		t.Fatalf("re-pesée refusée après l'anti-rebond : %+v", again)
	}
	b.awaitPrint()
	if n := len(b.printer.Jobs()); n != 2 {
		t.Fatalf("%d étiquettes après re-pesée, attendu 2", n)
	}

	// Tare adjustment directly from Succeeded applies to the next label.
	b.awaitState(func(s stateDTO) bool { return s.State == "succeeded" })
	tared := decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":36}`), http.StatusAccepted)
	if !tared.Accepted {
		t.Fatalf("POST /api/v1/tare depuis succeeded refusé : %+v", tared)
	}
	b.awaitState(func(s stateDTO) bool { return s.Weight.TareG == 36 })
	decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","tare_g":36,"seen_weight_g":1236,"key":"01J9TARED3"}`),
		http.StatusAccepted)
	b.awaitPrint()
	if jobs := b.printer.Jobs(); len(jobs) != 3 || jobs[2].Label.NetWeight != 1200 {
		t.Fatalf("étiquette après tare = %+v, attendu 3 jobs avec net 1200", jobs)
	}
}

// TestTareCorrectionAfterInvalidTareRefusal verifies that a customer refused for
// TARE_INVALID can enter a corrected tare without removing the container.
func TestTareCorrectionAfterInvalidTareRefusal(t *testing.T) {
	b := newBench(t)
	b.feed(52, 2)

	decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":200}`), http.StatusAccepted)
	refused := decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","tare_g":200,"seen_weight_g":52,"key":"01J9BADTARE"}`),
		http.StatusOK)
	if refused.Accepted || refused.Code != domain.CodeTareInvalid {
		t.Fatalf("refus attendu %s, reçu %+v", domain.CodeTareInvalid, refused)
	}
	b.awaitState(func(s stateDTO) bool { return s.State == "rejected" && s.Message != nil })

	decodeStatus[ackDTO](t, b.post("/api/v1/tare", `{"tare_g":14}`), http.StatusAccepted)
	fixed := b.awaitState(func(s stateDTO) bool { return s.Weight.TareG == 14 })
	if fixed.Message != nil {
		t.Fatalf("bandeau de refus conservé après correction : %+v", fixed.Message)
	}
	if fixed.Weight.NetText != "0,038" {
		t.Fatalf("net_text = %q, attendu 0,038", fixed.Weight.NetText)
	}

	decodeStatus[ackDTO](t,
		b.post("/api/v1/weigh", `{"product_id":"4412","tare_g":14,"seen_weight_g":52,"key":"01J9GOODTARE"}`),
		http.StatusAccepted)
	b.awaitPrint()
	if got := b.printer.Jobs()[0].Label.NetWeight; got != 38 {
		t.Fatalf("poids net imprimé = %d g, attendu 38", got)
	}
}

// TestContainerLabelHTTPRoute covers POST /api/v1/container-label: disabled refusal,
// valid print without barcode, idempotent replay, empty plate refusal, and 400 on
// negative weights (ADR-067).
func TestContainerLabelHTTPRoute(t *testing.T) {
	b := newBench(t)
	b.feed(178, 1)

	disabled := decodeStatus[ackDTO](t,
		b.post("/api/v1/container-label", `{"seen_weight_g":178,"key":"01JCONT0"}`),
		http.StatusOK)
	if disabled.Accepted || disabled.Code != "CONTAINER_LABEL_DISABLED" {
		t.Fatalf("disabled ack = %+v", disabled)
	}

	cfg := b.hub.Config()
	cfg.UI.ContainerLabel = true
	if _, err := b.station.Reload(station.ReloadRequest{Next: cfg}); err != nil {
		t.Fatalf("Reload : %v", err)
	}

	bad := b.post("/api/v1/container-label", `{"seen_weight_g":-5,"key":"01JNEG"}`)
	bad.Body.Close()
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("negative seen weight status = %d, want 400", bad.StatusCode)
	}

	accepted := decodeStatus[ackDTO](t,
		b.post("/api/v1/container-label", `{"seen_weight_g":178,"key":"01JCONT1"}`),
		http.StatusAccepted)
	if !accepted.Accepted || accepted.JobID == "" {
		t.Fatalf("accepted ack = %+v", accepted)
	}
	b.awaitPrint()
	jobs := b.printer.Jobs()
	if len(jobs) != 1 || !jobs[0].Label.Container || jobs[0].Label.GrossWeight != 178 || jobs[0].Label.Barcode != "" {
		t.Fatalf("printed jobs = %+v", jobs)
	}

	// Replay with same key returns same ack and does not print twice.
	replayed := decodeStatus[ackDTO](t,
		b.post("/api/v1/container-label", `{"seen_weight_g":178,"key":"01JCONT1"}`),
		http.StatusAccepted)
	if replayed.JobID != accepted.JobID || len(b.printer.Jobs()) != 1 {
		t.Fatalf("replay = %+v, jobs=%d", replayed, len(b.printer.Jobs()))
	}

	b.awaitState(func(s stateDTO) bool { return s.State == "succeeded" })
	b.feed(0, 2)
	b.awaitState(func(s stateDTO) bool { return s.State == "idle" })

	empty := decodeStatus[ackDTO](t,
		b.post("/api/v1/container-label", `{"seen_weight_g":0,"key":"01JEMPTY"}`),
		http.StatusOK)
	if empty.Accepted || empty.Code != domain.CodeScaleEmpty {
		t.Fatalf("empty ack = %+v, want SCALE_EMPTY", empty)
	}
}

// --- Helpers ----------------------------------------------------------------

// awaitState advances the clock until the published state satisfies the condition.
//
// Advancing is necessary and is not a wait: publish throttles at 10 Hz, so a change
// decided on a frozen clock is held until the next tick. On the fake clock those ticks
// cost microseconds.
func (b *bench) awaitState(holds func(stateDTO) bool) stateDTO {
	b.t.Helper()
	for i := 0; i < 50; i++ {
		if got := b.state(); holds(got) {
			return got
		}
		b.advance(200 * time.Millisecond)
	}
	b.t.Fatal("l'état publié n'a jamais satisfait la condition attendue")
	return stateDTO{}
}

// amountsOf indexes the price lines of a label by tier code, which is how §16.3 reads
// them.
func amountsOf(label *labelDTO) map[string]string {
	out := make(map[string]string, len(label.Prices))
	for _, price := range label.Prices {
		out[price.Code] = price.AmountText
	}
	return out
}

// decodeStatus reads one body after asserting its status.
func decodeStatus[T any](t *testing.T, response *http.Response, want int) T {
	t.Helper()
	if response.StatusCode != want {
		t.Fatalf("statut %d, attendu %d : %s", response.StatusCode, want, body(t, response))
	}
	return decode[T](t, response)
}
