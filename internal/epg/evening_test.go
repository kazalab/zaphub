package epg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadFixture(t *testing.T) ([]Programme, error) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "epg_sample.xml"))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	_, progs, err := Parse(f)
	return progs, err
}

func TestEveningProgrammes(t *testing.T) {
	progs, err := loadFixture(t)
	if err != nil {
		t.Fatal(err)
	}
	date := mustTime(t, "20260811000000 +0200")

	got := EveningProgrammes(progs, date)

	tf1 := got["TF1.fr"]
	if len(tf1) != 2 {
		t.Fatalf("TF1.fr: expected 2 evening programmes, got %d", len(tf1))
	}
	if tf1[0].Title != "Film du soir TF1" || tf1[1].Title != "Deuxième programme TF1" {
		t.Fatalf("TF1.fr unexpected selection: %+v", tf1)
	}

	fr2 := got["France2.fr"]
	if len(fr2) != 2 || fr2[0].Title != "Soirée France 2" || fr2[1].Title != "Suite France 2" {
		t.Fatalf("France2.fr unexpected selection: %+v", fr2)
	}

	// Only the 35 min episode is kept (Midi M6 is outside the slot).
	m6 := got["M6.fr"]
	if len(m6) != 1 || m6[0].Title != "Série courte M6" {
		t.Fatalf("M6.fr: expected the 35 min episode only, got %+v", m6)
	}
}

func TestEveningProgrammesOtherDay(t *testing.T) {
	progs, err := loadFixture(t)
	if err != nil {
		t.Fatal(err)
	}
	date := mustTime(t, "20260812000000 +0200")
	got := EveningProgrammes(progs, date)
	for _, ch := range []string{"TF1.fr", "France2.fr", "M6.fr"} {
		if len(got[ch]) != 0 {
			t.Fatalf("%s: expected no evening programmes on 2026-08-12, got %+v", ch, got[ch])
		}
	}
}

func TestEveningProgrammesCriteria(t *testing.T) {
	mk := func(ch, start, stop, title string) Programme {
		return Programme{
			Channel: ch,
			Start:   mustTime(t, start),
			Stop:    mustTime(t, stop),
			Title:   title,
		}
	}
	progs := []Programme{
		// start window boundaries
		mk("CH1.fr", "20260811204900 +0200", "20260811214900 +0200", "début 20:49 exclu"),
		mk("CH1.fr", "20260811205000 +0200", "20260811215000 +0200", "début pile 20:50"),
		mk("CH1.fr", "20260811235000 +0200", "20260812005000 +0200", "début pile 23:50"),
		mk("CH1.fr", "20260811235100 +0200", "20260812015100 +0200", "début 23:51 exclu"),
		// duration boundary (29 min excluded, 30 and 31 min kept)
		mk("CH2.fr", "20260811210000 +0200", "20260811212900 +0200", "29 min exclu"),
		mk("CH2.fr", "20260811212900 +0200", "20260811220000 +0200", "pile 31 min"),
		mk("CH2.fr", "20260811220000 +0200", "20260811223000 +0200", "30 min pile"),
		// short series slot in prime time (e.g. 4 × 35 min episodes) is kept
		mk("CH4.fr", "20260811211000 +0200", "20260811214500 +0200", "épisode 35 min"),
		// no limit: three long programmes in the window all returned
		mk("CH3.fr", "20260811210000 +0200", "20260811230000 +0200", "Long 1"),
		mk("CH3.fr", "20260811230000 +0200", "20260811235000 +0200", "Long 2"),
		mk("CH3.fr", "20260811235000 +0200", "20260812005000 +0200", "Long 3"),
	}
	date := mustTime(t, "20260811000000 +0200")

	got := EveningProgrammes(progs, date)

	ch1 := got["CH1.fr"]
	if len(ch1) != 2 || ch1[0].Title != "début pile 20:50" || ch1[1].Title != "début pile 23:50" {
		t.Fatalf("CH1.fr: start window not respected, got %+v", ch1)
	}

	ch2 := got["CH2.fr"]
	if len(ch2) != 2 || ch2[0].Title != "pile 31 min" || ch2[1].Title != "30 min pile" {
		t.Fatalf("CH2.fr: duration boundary not respected, got %+v", ch2)
	}

	ch4 := got["CH4.fr"]
	if len(ch4) != 1 || ch4[0].Title != "épisode 35 min" {
		t.Fatalf("CH4.fr: 35 min episode not kept, got %+v", ch4)
	}

	ch3 := got["CH3.fr"]
	if len(ch3) != 3 || ch3[0].Title != "Long 1" || ch3[1].Title != "Long 2" || ch3[2].Title != "Long 3" {
		t.Fatalf("CH3.fr: no-limit selection not respected, got %+v", ch3)
	}
}

func TestEveningDays(t *testing.T) {
	mk := func(ch, start, stop, title string) Programme {
		return Programme{
			Channel: ch,
			Start:   mustTime(t, start),
			Stop:    mustTime(t, stop),
			Title:   title,
		}
	}
	progs := []Programme{
		mk("CH1.fr", "20260810210000 +0200", "20260810223000 +0200", "soir du 10"),
		mk("CH2.fr", "20260810211000 +0200", "20260810214500 +0200", "soir du 10 aussi"),
		mk("CH1.fr", "20260811210000 +0200", "20260811223000 +0200", "soir du 11"),
		// not eligible: before the window, outside the slot, too short
		mk("CH1.fr", "20260809210000 +0200", "20260809223000 +0200", "soir du 9"),
		mk("CH1.fr", "20260812190000 +0200", "20260812230000 +0200", "trop tôt le 12"),
		mk("CH1.fr", "20260812100000 +0200", "20260812123000 +0200", "midi le 12"),
		mk("CH3.fr", "20260812210000 +0200", "20260812212900 +0200", "trop court le 12"),
	}

	check := func(from string, want ...string) {
		t.Helper()
		got := EveningDays(progs, mustTime(t, from))
		if got == nil {
			t.Fatalf("from %s: expected a list, got nil", from)
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("from %s: got %v, want %v", from, got, want)
		}
	}
	// The caller decides how far back the navigation goes (the API passes
	// "yesterday"): here the window starts on the 11th, so no 10th.
	check("20260811003000 +0200", "2026-08-11")
	// Caller including the day before gets the 10th too; dates unique and sorted.
	check("20260810235900 +0200", "2026-08-10", "2026-08-11")
	// Nothing eligible: empty list, never nil.
	check("20260812000000 +0200")

	// Fixture: only the 11th has evening programmes.
	fixture, err := loadFixture(t)
	if err != nil {
		t.Fatal(err)
	}
	fixtureDays := EveningDays(fixture, mustTime(t, "20260811120000 +0200"))
	if strings.Join(fixtureDays, ",") != "2026-08-11" {
		t.Fatalf("fixture from the 11th: got %v", fixtureDays)
	}
	if d := EveningDays(fixture, mustTime(t, "20260812000000 +0200")); d == nil || len(d) != 0 {
		t.Fatalf("fixture from the 12th: expected an empty list, got %v", d)
	}
}

func TestStoreNow(t *testing.T) {
	progs, err := loadFixture(t)
	if err != nil {
		t.Fatal(err)
	}
	s := NewStore()
	s.Update(nil, progs)

	current := s.Now(mustTime(t, "20260811213000 +0200"))
	if p, ok := current["TF1.fr"]; !ok || p.Title != "Film du soir TF1" {
		t.Fatalf("expected Film du soir TF1 at 21:30, got %+v", p)
	}
	if p, ok := current["M6.fr"]; !ok || p.Title != "Série courte M6" {
		t.Fatalf("expected Série courte M6 on M6.fr at 21:30, got %+v", p)
	}

	// Crossing midnight: 22:40-00:05 should be active at 23:30
	current = s.Now(mustTime(t, "20260811233000 +0200"))
	if p, ok := current["TF1.fr"]; !ok || p.Title != "Deuxième programme TF1" {
		t.Fatalf("expected Deuxième programme TF1 at 23:30, got %+v", p)
	}
}
