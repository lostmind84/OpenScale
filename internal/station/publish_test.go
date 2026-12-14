package station

import (
	"context"
	"errors"
	"testing"
	"time"

	"openscale/internal/domain"
)

// What reaches a screen, and when: the throttle and the forced heartbeat of §13.3, a
// slow subscriber that never holds the loop back, and the two things a snapshot carries
// that expire on their own — the banner and the reprint bar.

// TestAChangeInsideTheThrottleGoesOutOnTheNextTick pins both halves of the
// publication rule at once: nothing is emitted twice inside 100 ms, and what was
// held back is emitted on the very next tick rather than waiting for the 500 ms
// heartbeat.
func TestAChangeInsideTheThrottleGoesOutOnTheNextTick(t *testing.T) {
	b := newBench(t)
	snapshots, unsubscribe := b.hub.Subscribe()
	defer unsubscribe()
	<-snapshots // the state a new subscriber gets at once

	b.tick() // a publication happens here, and fixes the throttle window
	drain(snapshots)

	// Same instant as the last publication: the change is held back.
	b.push(1236, domain.Stable)
	b.flush()
	if len(snapshots) != 0 {
		t.Fatal("un changement a été publié dans les 100 ms de la publication précédente")
	}

	b.tick()
	if len(snapshots) != 1 {
		t.Fatal("le snapshot retenu par le throttle n'est jamais parti")
	}
	if got := (<-snapshots).Weight.Gross; got != 1236 {
		t.Fatalf("poids publié %d g, attendu 1236 g", got)
	}
}

// drain empties a subscriber channel without blocking.
func drain(snapshots <-chan Snapshot) {
	for {
		select {
		case <-snapshots:
		default:
			return
		}
	}
}

// TestPublicationIsThrottledAndStillBeats checks both halves of §13.3 at once:
// nothing is published twice in 100 ms, and something is published at least every
// 500 ms even when nothing changes.
func TestPublicationIsThrottledAndStillBeats(t *testing.T) {
	b := newBench(t)
	snapshots, unsubscribe := b.hub.Subscribe()
	defer unsubscribe()
	<-snapshots // the state a new subscriber gets at once

	// Nothing changes for two seconds: the forced heartbeat must still fire, and
	// it must not fire ten times a second.
	beats := 0
	for i := 0; i < 20; i++ {
		b.tick()
		select {
		case <-snapshots:
			beats++
		default:
		}
	}
	if beats == 0 {
		t.Fatal("aucun battement en 2 s : un navigateur reconnecté resterait sur un bandeau figé")
	}
	if beats > 8 {
		t.Fatalf("%d battements en 2 s alors que rien ne change : le throttle ne tient pas", beats)
	}
}

// TestASlowSubscriberNeverHoldsTheHub proves the drop-old rule: a subscriber that
// stops reading gets the stale snapshot dropped, never the loop blocked.
func TestASlowSubscriberNeverHoldsTheHub(t *testing.T) {
	b := newBench(t)
	snapshots, unsubscribe := b.hub.Subscribe()
	defer unsubscribe()

	// Never read from snapshots, and keep the station busy.
	for i := 0; i < 50; i++ {
		b.push(domain.Grams(1000+i), domain.Stable)
		b.tick()
	}
	if got := b.hub.State().Weight.Gross; got != 1049 {
		t.Fatalf("dernier poids %d g, attendu 1049 g : la boucle a été retenue par un abonné", got)
	}
	if n := len(snapshots); n > subscriberDepth {
		t.Fatalf("%d snapshots en attente, capacité %d", n, subscriberDepth)
	}
}

// TestABannerExpiresOnTheInjectedClock: what really ends a message is the physical
// signal, and these durations only bound a message nobody came back for.
func TestABannerExpiresOnTheInjectedClock(t *testing.T) {
	b := newBench(t)
	b.feed(8, 2)
	b.tap("too-light", 8)
	b.tick()

	message := b.hub.State().Message
	if message == nil {
		t.Fatal("aucun bandeau après un refus")
	}
	if message.Code != domain.CodeWeightTooLow {
		t.Fatalf("code du bandeau %q, attendu %q", message.Code, domain.CodeWeightTooLow)
	}

	b.advance(domain.RejectMessageDuration + time.Second)
	if got := b.hub.State().Message; got != nil {
		t.Fatalf("le bandeau %q survit à sa durée", got.Text)
	}
}

// TestTheScaleLossBannerHasNoExpiry: a station with no scale does not stop having
// no scale because five seconds went by.
func TestTheScaleLossBannerHasNoExpiry(t *testing.T) {
	b := newBench(t)
	b.disconnect(errors.New("câble débranché"))
	b.tick()

	message := b.hub.State().Message
	if message == nil {
		t.Fatal("aucun bandeau après la perte de la balance")
	}
	if !message.ExpiresAt.IsZero() {
		t.Fatalf("le bandeau de perte de balance expire à %s", message.ExpiresAt)
	}
	b.advance(time.Hour)
	if b.hub.State().Message == nil {
		t.Fatal("le bandeau de perte de balance a disparu tout seul")
	}
}

// TestTheReprintBarIsPermanentInsideItsWindow is §8.5: one reprint per label,
// marked, inside reprint_window_s.
func TestTheReprintBarIsPermanentInsideItsWindow(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)
	first := b.tap("original", 1236)
	b.awaitJournal()
	b.tick()

	s := b.hub.State()
	if !s.ReprintAvailable {
		t.Fatal("la barre de réimpression n'est pas active juste après une étiquette")
	}

	ctx := context.Background()
	ack, err := b.hub.Submit(ctx, domain.ReprintRequested{JobID: first.JobID, Key: "reprint-1"}, "reprint-1")
	if err != nil {
		t.Fatalf("Submit(ReprintRequested) : %v", err)
	}
	if !ack.Accepted {
		t.Fatalf("réimpression refusée dans sa fenêtre : %s", ack.Message)
	}
	row := b.awaitJournal()
	if row.Result != domain.ResultReprint {
		t.Fatalf("résultat %q, attendu %q", row.Result, domain.ResultReprint)
	}

	// One reprint only.
	again, err := b.hub.Submit(ctx, domain.ReprintRequested{Key: "reprint-2"}, "reprint-2")
	if err != nil {
		t.Fatalf("Submit : %v", err)
	}
	if again.Accepted {
		t.Fatal("une seconde réimpression a été acceptée")
	}
	if n := len(b.printer.Jobs()); n != 2 {
		t.Fatalf("%d étiquettes, attendu 2 (l'originale et sa réimpression)", n)
	}
}

// TestTareUpdatesSnapshotNetWeightAndClearsRefusalBanner checks that confirming a
// tare publishes Weight.Tare and Weight.Net = Gross - Tare, and clears any prior
// Rejected banner message without requiring the container to leave the plate.
func TestTareUpdatesSnapshotNetWeightAndClearsRefusalBanner(t *testing.T) {
	b := newBench(t)
	b.feed(52, 2)
	ctx := context.Background()

	ack, err := b.hub.Submit(ctx, domain.TareTapped{}, "")
	if err != nil || !ack.Accepted {
		t.Fatalf("TareTapped = %+v, err = %v", ack, err)
	}
	ack, err = b.hub.Submit(ctx, domain.TareConfirmed{Tare: 14}, "")
	if err != nil || !ack.Accepted {
		t.Fatalf("TareConfirmed = %+v, err = %v", ack, err)
	}
	b.tick()

	s := b.hub.State()
	if s.Weight.Gross != 52 || s.Weight.Tare != 14 || s.Weight.Net != 38 || s.Tare != 14 {
		t.Fatalf("snapshot weight/tare = %+v (tare=%d), want 52/14/38", s.Weight, s.Tare)
	}
	if s.State != domain.WeightPresent && s.State != domain.WeightStable {
		t.Fatalf("state = %s, want weight_present or weight_stable", s.State)
	}

	// An invalid tare moves to Rejected with a warning message; fixing the tare
	// clears the stale refusal message once the station leaves Rejected.
	refused, err := b.hub.Submit(ctx, domain.ProductTapped{
		ProductID: garlicID, Tare: 200, SeenWeight: 52, Key: "k-bad-tare",
	}, "k-bad-tare")
	if err != nil || refused.Accepted {
		t.Fatalf("expected refusal, got %+v (err=%v)", refused, err)
	}
	b.tick()
	if got := b.hub.State(); got.State != domain.Rejected || got.Message == nil {
		t.Fatalf("after refusal: state=%s message=%v", got.State, got.Message)
	}

	if _, err := b.hub.Submit(ctx, domain.TareTapped{}, ""); err != nil {
		t.Fatalf("TareTapped from Rejected: %v", err)
	}
	if _, err := b.hub.Submit(ctx, domain.TareConfirmed{Tare: 14}, ""); err != nil {
		t.Fatalf("TareConfirmed after Rejected: %v", err)
	}
	b.tick()

	after := b.hub.State()
	if after.Message != nil {
		t.Fatalf("stale refusal message survived tare fix: %+v", after.Message)
	}
	if after.Weight.Tare != 14 || after.Weight.Net != 38 {
		t.Fatalf("after fix weight = %+v, want tare 14 net 38", after.Weight)
	}
}

// TestLeavingSucceededClearsSuccessBanner ensures that opening tare or starting a
// new weighing directly from Succeeded clears the previous « Étiquette envoyée. »
// banner immediately.
func TestLeavingSucceededClearsSuccessBanner(t *testing.T) {
	b := newBench(t)
	b.feed(1236, 2)
	b.tap("first-print", 1236)
	b.awaitJournal()
	b.tick()

	s := b.hub.State()
	if s.State != domain.Succeeded || s.Message == nil {
		t.Fatalf("expected Succeeded with banner, got state=%s message=%v", s.State, s.Message)
	}

	if _, err := b.hub.Submit(context.Background(), domain.TareTapped{}, ""); err != nil {
		t.Fatalf("TareTapped from Succeeded: %v", err)
	}
	b.tick()
	after := b.hub.State()
	if after.State != domain.EnteringTare {
		t.Fatalf("state = %s, want entering_tare", after.State)
	}
	if after.Message != nil {
		t.Fatalf("stale success banner survived transition out of Succeeded: %+v", after.Message)
	}
}

// TestHubContainerLabelPrintsWithoutWritingJournalOrClobberingReprint ensures an
// enabled station prints a 1-copy container label, logs technically, leaves weighings
// untouched, and preserves the prior product reprint bar.
func TestHubContainerLabelPrintsWithoutWritingJournalOrClobberingReprint(t *testing.T) {
	b := newBench(t)
	cfg := b.hub.Config()
	cfg.UI.ContainerLabel = true
	if _, err := b.station.Reload(ReloadRequest{Next: cfg}); err != nil {
		t.Fatalf("Reload : %v", err)
	}

	b.feed(1236, 1)
	b.tap("prod-1", 1236)
	b.awaitPrint()
	b.awaitJournal()
	b.tick()
	beforeLast := b.hub.State().LastLabel

	b.feed(0, 2)
	b.feed(178, 3)
	ack, err := b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		SeenWeight: 178, Key: "cont-1",
	}, "cont-1")
	if err != nil || !ack.Accepted {
		t.Fatalf("container submit = %+v (err=%v)", ack, err)
	}
	b.awaitPrint()
	awaitCondition(t, func() bool {
		b.tick()
		return b.hub.State().State == domain.Succeeded
	}, "la station n'est pas revenue à Succeeded après l'impression du contenant")

	jobs := b.printer.Jobs()
	if len(jobs) != 2 || !jobs[1].Label.Container || jobs[1].Label.GrossWeight != 178 || jobs[1].Copies != 1 {
		t.Fatalf("container job = %+v", jobs)
	}
	if b.journal.count() != 1 {
		t.Fatalf("weighings count = %d, want 1 (container label must not write weighings)", b.journal.count())
	}
	after := b.hub.State()
	if after.LastLabel == nil || beforeLast == nil || after.LastLabel.JobID != beforeLast.JobID {
		t.Fatalf("reprint LastLabel changed from %+v to %+v", beforeLast, after.LastLabel)
	}
}

// TestEnteringPrintingOrTareClearsStaleRefusalWarning ensures a warning banner left
// on WeightPresent/WeightStable (e.g. WEIGHT_CHANGED) is cleared as soon as the
// station moves into Printing or EnteringTare (I2).
func TestEnteringPrintingOrTareClearsStaleRefusalWarning(t *testing.T) {
	b := newBench(t, func(o *benchOptions) {
		o.config = func(c *domain.Config) {
			c.UI.ContainerLabel = true
		}
	})
	b.feed(178, 2)

	// Trigger a container WEIGHT_CHANGED warning that stays on WeightStable.
	ack, err := b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		SeenWeight: 50, Key: "cont-moved",
	}, "cont-moved")
	if err != nil || ack.Accepted {
		t.Fatalf("moved submit = %+v (err=%v), want refused", ack, err)
	}
	b.tick()
	if msg := b.hub.State().Message; msg == nil || msg.Code != "WEIGHT_CHANGED" {
		t.Fatalf("expected WEIGHT_CHANGED banner, got %+v", msg)
	}

	// Entering Printing must clear that stale warning immediately while printing runs.
	b.printer.Hang()
	ack, err = b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		SeenWeight: 178, Key: "cont-ok",
	}, "cont-ok")
	if err != nil || !ack.Accepted {
		b.printer.Release()
		t.Fatalf("valid container submit = %+v (err=%v)", ack, err)
	}
	awaitCondition(t, func() bool { return b.printer.Held() == 1 }, "le job d'impression contenant n'a pas atteint l'imprimante")
	b.tick()
	printingState := b.hub.State()
	if printingState.State != domain.Printing {
		b.printer.Release()
		t.Fatalf("state = %s, want printing", printingState.State)
	}
	if printingState.Message != nil {
		b.printer.Release()
		t.Fatalf("stale warning banner survived entry into Printing: %+v", printingState.Message)
	}
	b.printer.Release()
	b.awaitPrint()
	awaitCondition(t, func() bool {
		b.tick()
		return b.hub.State().State == domain.Succeeded
	}, "la station n'est pas passée en Succeeded")

	// Start a fresh weighing refusal in WeightStable and open Tare: EnteringTare clears it too.
	b.feed(0, 2)
	b.feed(178, 2)
	ack, err = b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		SeenWeight: 50, Key: "cont-moved-2",
	}, "cont-moved-2")
	if err != nil || ack.Accepted {
		t.Fatalf("second moved submit = %+v (err=%v)", ack, err)
	}
	b.tick()
	if msg := b.hub.State().Message; msg == nil {
		t.Fatal("expected warning banner before TareTapped")
	}
	if _, err := b.hub.Submit(context.Background(), domain.TareTapped{}, ""); err != nil {
		t.Fatalf("TareTapped : %v", err)
	}
	b.tick()
	afterTare := b.hub.State()
	if afterTare.State != domain.EnteringTare || afterTare.Message != nil {
		t.Fatalf("after TareTapped: state=%s message=%+v, want entering_tare with nil message",
			afterTare.State, afterTare.Message)
	}
}

// TestContainerLabelInteractionDefersPendingCatalogSwap verifies that submitting
// ContainerLabelRequested refreshes lastInteraction even when the state stays Idle (I3).
func TestContainerLabelInteractionDefersPendingCatalogSwap(t *testing.T) {
	b := newBench(t, func(o *benchOptions) {
		o.config = func(c *domain.Config) {
			c.UI.ContainerLabel = true
		}
	})
	initial := b.hub.Catalog()
	next := twoProductCatalog()

	// Bring weight on and off the plate so lastInteraction is anchored to current time,
	// with the pending catalog waiting while the customer finishes using the scale.
	b.push(1236, domain.Stable)
	b.tick()
	if err := b.hub.PushCatalog(context.Background(), &CatalogBatch{Catalog: next}); err != nil {
		t.Fatalf("PushCatalog : %v", err)
	}
	b.push(0, domain.Stable)
	b.tick()
	b.advance(domain.MaxSwitchIdle - time.Second)
	if b.hub.Catalog() != initial {
		t.Fatal("le catalogue a basculé avant MaxSwitchIdle")
	}

	// Refused request on empty scale keeps state Idle, but must postpone the swap.
	ack, err := b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		SeenWeight: 0, Key: "cont-idle-refused",
	}, "cont-idle-refused")
	if err != nil || ack.Accepted {
		t.Fatalf("submit = %+v (err=%v)", ack, err)
	}
	b.advance(2 * time.Second)
	if b.hub.Catalog() != initial {
		t.Fatal("le catalogue a basculé alors que ContainerLabelRequested venait d'interagir")
	}

	b.advance(domain.MaxSwitchIdle)
	awaitCondition(t, func() bool { return b.hub.Catalog() == next },
		"le catalogue n'a pas basculé après expiration du délai d'inactivité")
}

// TestScaleLostManualContainerLabelKeepsScaleDisconnectedAndAllowsSecondPrint ensures
// that during an outage with manual entry enabled, scaleHealth stays disconnected across
// Succeeded and allows a second manual container print until reconnection (I5).
func TestScaleLostManualContainerLabelKeepsScaleDisconnectedAndAllowsSecondPrint(t *testing.T) {
	b := newBench(t, func(o *benchOptions) {
		o.config = func(c *domain.Config) {
			c.UI.ContainerLabel = true
			c.Scale.ManualEntryAllowed = true
		}
	})
	b.feed(1236, 2)
	b.disconnect(errors.New("COM8: offline"))
	awaitCondition(t, func() bool {
		b.tick()
		return b.hub.State().State == domain.ScaleLost
	}, "la station n'est pas passée en ScaleLost")

	ack, err := b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		ManualWeight: 178, Key: "cont-man-1",
	}, "cont-man-1")
	if err != nil || !ack.Accepted {
		t.Fatalf("first manual container submit = %+v (err=%v)", ack, err)
	}
	b.awaitPrint()
	awaitCondition(t, func() bool {
		b.tick()
		return b.hub.State().State == domain.Succeeded
	}, "la station n'est pas passée en Succeeded après la 1re étiquette manuelle")
	if b.hub.State().Scale.Connected {
		t.Fatal("scale.connected est repassé à true pendant la coupure balance")
	}

	b.advance(domain.ReweighCooldown + 100*time.Millisecond)
	ack2, err := b.hub.Submit(context.Background(), domain.ContainerLabelRequested{
		ManualWeight: 250, Key: "cont-man-2",
	}, "cont-man-2")
	if err != nil || !ack2.Accepted {
		t.Fatalf("second manual container submit = %+v (err=%v)", ack2, err)
	}
	b.awaitPrint()
	awaitCondition(t, func() bool {
		b.tick()
		return b.hub.State().State == domain.Succeeded
	}, "la station n'est pas passée en Succeeded après la 2e étiquette manuelle")

	b.reconnect()
	awaitCondition(t, func() bool {
		b.tick()
		return b.hub.State().Scale.Connected
	}, "scale.connected n'est pas repassé à true après reconnexion")
}
