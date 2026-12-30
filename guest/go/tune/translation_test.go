package tune

// The locale files that are not the English one.
//
// A MISSING ENTRY IS NOT A DEFECT AND IS NOT REPORTED AS ONE. Factorio falls
// back to English for a key a translation does not have, so an English string
// added without its translation is a line in English and not an `Unknown key`,
// and a gate that refused it would make every new sentence wait on somebody who
// writes the other language. `go test -v` lists them.
//
// What is an error is a translation saying something English does not: a key
// nothing asks for any more, a sentence that lost its number, or an instruction
// naming a row of the menu that is not there.

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	fkrecipes "github.com/Techrocket9/fkrecipes/go"
)

// translationOnly is the sections a translation has and English does not: the
// mod list reads the English title and description from info.json, and a
// translated one can only come from a locale file.
var translationOnly = map[string]bool{"mod-name": true, "mod-description": true}

// librarySection is where the sentences FkRecipes writes for a player are
// translated. The English for them is in the library, so the English file has no
// such section and TestTranslationsOfTheLibrarysSentences is what reads it.
const librarySection = ModName + "-fkrecipes"

// parameter is what the guest or the engine fills in.
var parameter = regexp.MustCompile(`__[A-Za-z0-9_-]+?__`)

func parameters(s string) []string {
	p := parameter.FindAllString(s, -1)
	slices.Sort(p)
	return p
}

// translationFiles is locale directory -> text, for every directory but `en`.
func translationFiles(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob(repoFile(t, "mod-data", "locale", "*", "*.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		lang := filepath.Base(filepath.Dir(f))
		if lang == "en" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, two := out[lang]; two {
			t.Fatalf("%s has two .cfg files, and the tests here read one", lang)
		}
		out[lang] = string(b)
	}
	return out
}

// translations is locale directory -> entries, for every directory but `en`.
func translations(t *testing.T) map[string][]fkrecipes.LocaleEntry {
	t.Helper()
	out := map[string][]fkrecipes.LocaleEntry{}
	for lang, cfg := range translationFiles(t) {
		out[lang] = fkrecipes.LocaleEntries(cfg)
	}
	if len(out["zh-CN"]) == 0 {
		t.Fatal("no zh-CN entries were read, so nothing below would check anything")
	}
	return out
}

func TestTranslationsSayNothingEnglishDoesNot(t *testing.T) {
	en := localeSections(t)
	for lang, entries := range translations(t) {
		have := map[string]bool{}
		for _, e := range entries {
			id := "[" + e.Section + "] " + e.Key
			if have[id] {
				t.Errorf("%s: %s is written twice", lang, id)
			}
			have[id] = true
			if translationOnly[e.Section] {
				if e.Key != ModName {
					t.Errorf("%s: %s names a mod that is not this one", lang, id)
				}
				continue
			}
			if e.Section == librarySection {
				continue
			}
			want, ok := en[e.Section][e.Key]
			if !ok {
				t.Errorf("%s: %s has no English entry, so nothing asks for it", lang, id)
				continue
			}
			if got, want := parameters(e.Value), parameters(want); !slices.Equal(got, want) {
				t.Errorf("%s: %s has the parameters %v and English has %v", lang, id, got, want)
			}
		}
		for _, e := range fkrecipes.LocaleEntries(localeText(t)) {
			if id := "[" + e.Section + "] " + e.Key; !have[id] {
				t.Logf("%s: %s is not translated and shows in English", lang, id)
			}
		}
	}
}

// TestTranslationsOfTheLibrarysSentences: the lines FkRecipes adds under the
// startup settings and into a recipe's or a technology's tooltip. The library
// checks them itself: a key it does not have, a lost `__1__`, a translated
// `default`. What a file leaves out shows in English and is logged, as above; it
// is also how a sentence a new version of the library adds is noticed.
//
// `go test -v -run LibrarysSentences ./tune/` prints the English to translate,
// with a comment on each entry saying where it appears.
func TestTranslationsOfTheLibrarysSentences(t *testing.T) {
	if testing.Verbose() { // and not on a failure, where it buries the finding
		t.Log(Plan().LocaleTemplate(ModName))
	}
	for lang, cfg := range translationFiles(t) {
		for _, finding := range fkrecipes.CheckTranslation(ModName, cfg) {
			t.Errorf("%s: %s", lang, finding)
		}
		for _, missing := range Plan().MissingTranslations(ModName, cfg) {
			t.Logf("%s: %s", lang, missing)
		}
	}
	// An English entry would replace the library's own English in every language
	// that has no translation, and would not follow it when it changes.
	if _, ok := localeSections(t)[librarySection]; ok {
		t.Errorf("the English file has a [%s] section", librarySection)
	}
}

// TestTranslationsLeaveTheIncumbentsNameAlone holds the reason written beside
// `balancer-part` in the English file. That entry is the incumbent's own English
// text, so it renames nothing. The incumbent's text in any other language is not
// ours to know, and an entry here would replace it in a game that has both.
func TestTranslationsLeaveTheIncumbentsNameAlone(t *testing.T) {
	for lang, entries := range translations(t) {
		for _, e := range entries {
			if e.Section == "entity-name" && e.Key == "balancer-part" {
				t.Errorf("%s: [entity-name] balancer-part would rename Belt Balancer "+
					"2's or 3's own entity for a player who still has it", lang)
			}
		}
	}
}

// TestTranslationsNameRowsTheMenuHas is
// TestEveryMessageThatNamesASettingNamesARealOne for the other languages. It
// looks for the label rather than for a quotation mark, because each language
// has its own; a parenthetical at the end of the label is dropped, as there.
func TestTranslationsNameRowsTheMenuHas(t *testing.T) {
	for lang, entries := range translations(t) {
		text := map[string]string{}
		for _, e := range entries {
			text[e.Section+"."+e.Key] = e.Value
		}
		for _, c := range []struct{ msgKey, setting string }{
			{"single-edge-grandfathered", SettingMultiEdgeParts},
			{"curved-exits-kept", SettingCurvedExits},
		} {
			msg, label := text["bbb."+c.msgKey], text["mod-setting-name."+c.setting]
			if msg == "" || label == "" {
				continue // shown in English, and the test above lists it
			}
			if i := strings.IndexAny(label, "(（"); i > 0 {
				label = strings.TrimSpace(label[:i])
			}
			if !strings.Contains(msg, label) {
				t.Errorf("%s: [bbb] %s does not name the row it sends the player to, "+
					"which the menu calls %q", lang, c.msgKey, label)
			}
		}
	}
}

// TestTranslationsKeepTheWordDefault: the science pack field ships holding the
// literal word `default`, which the library reads and which no locale changes.
// The dropdown's tooltip tells the player what that word does, and a translation
// that translated it names a word the field does not know.
func TestTranslationsKeepTheWordDefault(t *testing.T) {
	for lang, entries := range translations(t) {
		for _, e := range entries {
			if e.Section == "mod-setting-description" && e.Key == SettingTechCost &&
				!strings.Contains(e.Value, "default") {
				t.Errorf("%s: [%s] %s does not say `default`, the word the field below "+
					"it holds", lang, e.Section, e.Key)
			}
		}
	}
}
