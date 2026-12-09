// The cases below are ported from Flow Launcher's
// Flow.Launcher.Test/FuzzyMatcherTest.cs,
// https://github.com/Flow-Launcher/Flow.Launcher, Copyright (c) 2019
// Flow-Launcher and Copyright (c) 2015 Wox, under the MIT License that
// matcher.go reproduces. Changed by the dr-launcher authors: translated from
// NUnit to Go tests, and the accent and alphabet cases are left out, as
// matcher does not port those features.
package matcher

import (
	"sort"
	"testing"
)

const (
	chrome                          = "Chrome"
	candyCrushSagaFromKing          = "Candy Crush Saga from King"
	helpCureHopeRaiseOnMindEntity   = "Help cure hope raise on mind entity Chrome"
	uninstallOrChangePrograms       = "Uninstall or change programs on your computer"
	lastIsChrome                    = "Last is chrome"
	microsoftSQLServerManagementStd = "Microsoft SQL Server Management Studio"
	visualStudioCode                = "Visual Studio Code"
)

func TestMatchOrder(t *testing.T) {
	sources := []string{"file open in browser-test", "Install Package", "add new bsd", "Inste", "aac"}
	type hit struct {
		title string
		score int
	}
	var hits []hit
	for _, s := range sources {
		if r := Match("inst", s, PrecisionRegular); r.RawScore > 0 {
			hits = append(hits, hit{s, r.RawScore})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	want := []string{"Inste", "Install Package", "file open in browser-test"}
	if len(hits) != len(want) {
		t.Fatalf("hits = %v, want %v", hits, want)
	}
	for i, w := range want {
		if hits[i].title != w {
			t.Errorf("hit %d = %q, want %q (all: %v)", i, hits[i].title, w, hits)
		}
	}
}

func TestNotAllCharactersFound(t *testing.T) {
	if r := Match("Chrome", "Can have rum only in my glass", PrecisionRegular); r.RawScore != 0 {
		t.Errorf("RawScore = %d, want 0", r.RawScore)
	}
}

func TestRawScores(t *testing.T) {
	for _, c := range []struct {
		query, target string
		want          int
	}{
		{chrome, chrome, 157},
		{chrome, lastIsChrome, 145},
		{"chro", helpCureHopeRaiseOnMindEntity, 50},
		{"chr", helpCureHopeRaiseOnMindEntity, 30},
		{chrome, uninstallOrChangePrograms, 21},
		{chrome, candyCrushSagaFromKing, 0},
		{"sql", microsoftSQLServerManagementStd, 109},
		{"sql  manag", microsoftSQLServerManagementStd, 120},
	} {
		if got := Match(c.query, c.target, PrecisionRegular).RawScore; got != c.want {
			t.Errorf("Match(%q, %q).RawScore = %d, want %d", c.query, c.target, got, c.want)
		}
	}
}

func TestPrecision(t *testing.T) {
	for _, c := range []struct {
		query, target string
		precision     Precision
		want          bool
	}{
		{"goo", "Google Chrome", PrecisionRegular, true},
		{"chr", "Google Chrome", PrecisionLow, true},
		{"chr", "Chrome", PrecisionRegular, true},
		{"chr", helpCureHopeRaiseOnMindEntity, PrecisionRegular, false},
		{"chr", helpCureHopeRaiseOnMindEntity, PrecisionLow, true},
		{"chr", candyCrushSagaFromKing, PrecisionRegular, false},
		{"chr", candyCrushSagaFromKing, PrecisionNone, true},
		{"ccs", candyCrushSagaFromKing, PrecisionLow, true},
		{"cand", candyCrushSagaFromKing, PrecisionRegular, true},
		{"cand", helpCureHopeRaiseOnMindEntity, PrecisionRegular, false},
		{"vsc", visualStudioCode, PrecisionRegular, true},
		{"vs", visualStudioCode, PrecisionRegular, true},
		{"vc", visualStudioCode, PrecisionRegular, true},
		{"vts", visualStudioCode, PrecisionRegular, false},
		{"vcs", visualStudioCode, PrecisionRegular, false},
		{"wt", "Windows Terminal From Microsoft Store", PrecisionRegular, false},
		{"vsp", "Visual Studio 2019 Preview", PrecisionRegular, true},
		{"vsp", "2019 Visual Studio Preview", PrecisionRegular, true},
		{"2019p", "Visual Studio 2019 Preview", PrecisionRegular, true},
		{"exce", "OverLeaf-Latex: An online LaTeX editor", PrecisionRegular, false},
		{"term", "Windows Terminal (Preview)", PrecisionRegular, true},
		{"sql s managa", microsoftSQLServerManagementStd, PrecisionRegular, false},
		{"sql' s manag", microsoftSQLServerManagementStd, PrecisionRegular, false},
		{"sql s manag", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"sql manag", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"sql", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"sql serv", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"servez", microsoftSQLServerManagementStd, PrecisionRegular, false},
		{"sql servz", microsoftSQLServerManagementStd, PrecisionRegular, false},
		{"sql serv man", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"sql studio", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"mic", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"mssms", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"msms", microsoftSQLServerManagementStd, PrecisionRegular, true},
		{"chr", "Shutdown", PrecisionRegular, false},
		{"chr", "Change settings for text-to-speech and for speech recognition (if installed).", PrecisionRegular, false},
		{"ch r", "Change settings for text-to-speech and for speech recognition (if installed).", PrecisionRegular, true},
		{"a test", "This is a test", PrecisionRegular, true},
		{"test", "This is a test", PrecisionRegular, true},
		{"cod", visualStudioCode, PrecisionRegular, true},
		{"code", visualStudioCode, PrecisionRegular, true},
		{"codes", "Visual Studio Codes", PrecisionRegular, true},
	} {
		r := Match(c.query, c.target, c.precision)
		if got := r.PrecisionMet(); got != c.want {
			t.Errorf("Match(%q, %q) met precision %d = %v (raw %d), want %v",
				c.query, c.target, c.precision, got, r.RawScore, c.want)
		}
	}
}

func TestPrefersStartOfWordAndEarlierMatches(t *testing.T) {
	for _, c := range []struct{ query, better, worse string }{
		{"man", "Task Manager", "eManual"},
		{"term", "Windows Terminal", "Character Map"},
		{"winterm", "Windows Terminal", "Cygwin64 Terminal"},
		{"red", "red colour", "metro red"},
		{"red", "this red colour", "this colour red"},
		{"red", "this red colour", "this colour is very red"},
		{"red", "this red colour", "this colour is surprisingly super awesome red and cool"},
		{"red", "this colour is surprisingly super red very and cool", "this colour is surprisingly super very red and cool"},
		{"vim", "Vim", "Vim Diff"},
	} {
		b := Match(c.query, c.better, PrecisionRegular).Score()
		w := Match(c.query, c.worse, PrecisionRegular).Score()
		if b <= w {
			t.Errorf("%q: %q scored %d, not above %q's %d", c.query, c.better, b, c.worse, w)
		}
	}
}

func TestAcronymScores(t *testing.T) {
	for _, c := range []struct {
		query, target string
		want          int
	}{
		{"vsc", "Visual Studio Code", 100},
		{"jbr", "JetBrain Rider", 100},
		{"jr", "JetBrain Rider", 66},
		{"vs", "Visual Studio", 100},
		{"vs", "Visual Studio Preview", 66},
		{"vsp", "Visual Studio Preview", 100},
		{"pc", "postman canary", 100},
		{"psc", "Postman super canary", 100},
		{"psc", "Postman super Canary", 100},
		{"vsp", "Visual Studio", 0},
		{"vps", "Visual Studio", 0},
		{chrome, helpCureHopeRaiseOnMindEntity, 75},
		{"vs2", "Visual Studio 2019", 100},
		{"vs19", "Visual Studio 2019", 100},
		{"vs2019", "Visual Studio 2019", 100},
		{"v29", "Visual Studio 2019", 66},
		{"v2019", "Visual Studio 2019", 66},
		{"v19", "Visual Studio 2019", 66},
		{"vs19", "Visual Studio 2018", 0},
		{"vs19", "Visual Studio 19", 100},
		{"vs2019", "VisualStudio2019", 100},
		{"vs2019", "visualStudio2019", 100},
	} {
		if got := Match(c.query, c.target, PrecisionRegular).Score(); got != c.want {
			t.Errorf("Match(%q, %q).Score() = %d, want %d", c.query, c.target, got, c.want)
		}
	}
}

func TestIndicesAreRunes(t *testing.T) {
	r := Match("微信", "打开微信", PrecisionNone)
	if !r.Success || len(r.Indices) != 2 || r.Indices[0] != 2 || r.Indices[1] != 3 {
		t.Errorf("Match(微信, 打开微信) = %+v, want indices [2 3]", r)
	}
}
