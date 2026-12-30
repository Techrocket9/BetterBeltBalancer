# Translations (2026-12-29)

The mod ships nine languages beside English, one `mod-data/locale/<lang>/better-belt-balancer.cfg` each: zh-CN, ru, de, fr, pl, es-ES, ko, pt-BR and ja. The Chinese one is a player's; the other eight are machine translations, and say so at the top of the file.

## Why these nine

Wube publishes no figures by language. What stands in for them is the review count by language that Steam embeds in Factorio's store page (`rgLanguageOutliers` in the page source, read 2026-12-29; reviews by Steam purchasers, 199,153 in all):

| language | reviews | share |
|---|---|---|
| English | 119,815 | 60.2% |
| Russian | 21,100 | 10.6% |
| Simplified Chinese | 11,761 | 5.9% |
| German | 10,961 | 5.5% |
| French | 4,253 | 2.1% |
| Polish | 4,251 | 2.1% |
| Spanish | 4,051 | 2.0% |
| Korean | 3,683 | 1.8% |
| Brazilian Portuguese | 3,471 | 1.7% |
| Czech | 1,748 | 0.9% |
| Ukrainian | 1,719 | 0.9% |
| Traditional Chinese | 1,552 | 0.8% |
| Japanese | 1,527 | 0.8% |

The count halves after Brazilian Portuguese, and that is the cut. Japanese is the exception, taken on a second signal: of the mod portal's translation mods whose name or summary names exactly one language, Japanese has 134 with 32,210 downloads, third after Chinese (73, 121,939) and Russian (59, 42,227), and no other language outside the list passes 2,200. The ten languages are 92.8% of those reviews. A review's language is not a player's game language, and people review in English who play in something else, so read the order and not the percentages. Steam's own survey (November 2026, every game) puts the same languages in its top ten beside English, in a different order.

## The Chinese translation

SpringPizazz's translation pack Pizazz-CN added this mod in 0.2.4 (2026-10-11), covering all 58 entries 0.3.6 had plus the mod's title and description. The file here is theirs at `b81e496` of `AutumnPizazz/My-Factorio-Mods`, MIT, with the corrections and additions below. The licence notice is in full at the top of the file because the zip does not carry the repository's `LICENSE`; `LICENSE` and `README.md` credit it too.

**Added, 17 entries**, and the 26 of "The sentences FkRecipes composes" below: the lane-keeping and universal parts (names, descriptions, recipes, technologies) and the three universal-part messages. Drafted by Claude and not read by a Chinese speaker yet. 分道均衡器部件 (lane-keeping part) is a coinage; the game's own word for a belt's lanes, 运送线路, is what the descriptions use.

**Corrected**, against the game's `zh-CN` locale on 2.1.28:

| was | is | why |
|---|---|---|
| 「默认」 in the research cost tooltip | `default` | the science pack field holds the literal word `default`, which no locale changes |
| 单位数与秒数只要有一项不为 0 就生效 | 单位数与秒数各自不为 0 时生效 | each field is its own switch |
| 分拣器, 极速分拣器 | 基础分流器, 极速分流器 | the game's names for the splitters |
| 物流科技 (the three cost tiers) | 物流学 | the technology's name; 物流科技 reads as the green science pack |
| 自动化科技包 | 机自科技包 | the red science pack's name |
| 实验室 | 研究中心 | the lab's name |
| 地图 in two settings paths | 地图设置 | what the settings tab is called |
| 优先 as a noun (eleven entries) | 优先级 | the game's word for a priority |
| 提示框 | 提示信息 | the game's word for a tooltip |
| 逗号 in the two list tooltips | 英文逗号（,） | the list splits on the ASCII comma only, and a Chinese keyboard types ， |
| 横穿某个部件的表面, and 空闲面上 in the curve tooltip | 侧面有传送带横向经过, 横向铺在…空闲一侧 | the belt runs past the part's side, not over its surface |
| 多出的部分 | 新建的部分 | see "What a reviewer found in every language" |
| 每侧 | 输入侧和输出侧各自 | the same |

26 of the 59 entries both files have now read differently from theirs.

**Left out**: `[entity-name] balancer-part`. It is Belt Balancer 2's and 3's prototype, and an entry would replace their own Chinese name for it. The English file says why the English entry is harmless.

## The eight machine translations

Written by Claude from the English file with the game's own locale open for the terms, then read against the English by a second pass of three separate Claude reviewers (two or three languages each), whose corrections are in. No native speaker has read any of them, and the header of each file says so. `[mod-name]` is left out of these eight, so the mod keeps its English title.

### What a reviewer found in every language

These are places where the English is easy to translate wrongly. Read them before adding a tenth language.

- **"The extra piece" is the thing just built**, a part or a belt, and not a surplus: `priority-input-unconnected` uses the sentence where no limit is passed. In es, pt-BR and pl the first draft also used the word that file has for a balancer part.
- **"Per side" is the input side or the output side**, whichever has more belts (`limit.go`), and not an edge of the shape.
- **"With nothing behind it" is a belt nothing feeds from the rear.** The first de, ru and pl drafts read as nothing beyond it.
- **A belt "laid across a part's free face" runs along the part's side.** The ru, pl, fr, es-ES and pt-BR drafts had it perpendicular to the part, which is an ordinary straight exit.
- **"THESE WILL STOP WORKING ON FACTORIO 2.1" is the old balancers.** The clause before it is about new ones, and the fr, es-ES and pt-BR drafts said the new ones would stop.
- **A count can be 1**, and Polish needs `taśmociągi` for limits of 64 and 32; that form is wrong for a limit that does not end in 2, 3 or 4.
- **The two lists split on the ASCII comma only**, so zh-CN and ja name the half-width one.

## What checks it

`guest/go/tune/translation_test.go`, under `make check`, for every locale directory but `en`: no entry English does not have, the same `__1__` parameters, no `balancer-part` (it is Belt Balancer 2's and 3's), the two messages that name a settings row name one the menu has, and the research cost tooltip says `default`. `TestTranslationsOfTheLibrarysSentences` does the same for the FkRecipes section through the library's own `CheckTranslation`: a key the plan cannot reach, a lost `__1__`, a translated `default` or `none`, a misspelt section name, and it fails if the English file grows the section. **A missing translation is logged and does not fail**: Factorio shows the English string, and a gate there would make every new English sentence wait for a translator.

`factorio --dump-prototype-locale` with `locale=<lang>` in the config writes what the engine resolves for every prototype and startup setting, the composed tooltips and notes included. It does not cover the `[bbb]` messages or the controls.

## The sentences FkRecipes composes

Most of a startup setting's tooltip, and the note a recipe or a research carries when a setting was set aside or the mod set lacks something, is written by FkRecipes and not by this mod. Since go/v0.1.4 each of those sentences looks up `[better-belt-balancer-fkrecipes] <id>` first and falls back to the library's English, so a translation is one more section in each language's file. The library has 33 sentences and this mod's plan can reach 26 of them; all 26 are in all nine files, machine translated in zh-CN too.

**The English file has no such section, on purpose.** Factorio falls back to `locale/en`, so an entry there would be found by every language without its own, and it would be a second copy of a sentence the library owns. `cd guest/go && go test -v -run LibrarysSentences ./tune/` prints the 26 in English in the form a new language's file takes.

A second pass of three Claude reviewers read this batch as well. What to watch for:

- **`note-prerequisite-dropped` and `note-splice-dropped` are opposite directions**, this research needing `__1__` and `__1__` needing this research. The first Russian draft of the second could be read either way.
- **"Slot" is the game's own word for an inventory slot.** The ko, zh-CN and es-ES drafts used the word their file has for a map tile, and ru the word the game uses for upload slots.
- **"The mod's next name for it" is the next substitute in a list.** The ko and ja drafts read as "after that" and "the following".
- **A recipe change destroys what the new list does not use.** "Removed" reads as handed back in fr, es-ES and pt-BR; every file says it is lost.
- **"otherwise a whole number up to N" needs a verb of its own**, or it reads as the option supplying one.
- **The technology tree is what the game's screen is titled.** ko and ja had a literal translation, in `bbb-tech-cost` as well.

**The two higher cost options name their technology `logistics-2` and `logistics-3`** in every language, English included, as 0.3.11 does. Base has no `technology-name.logistics-2` for the library to quote, and defining one here would rename base's technology for every mod ([`fkrecipes-rounds.md`](../datastage/fkrecipes-rounds.md), "REMEDY (f)").

## What stays in English

What FkRecipes writes to the log file, and the text of a load it refuses. The `[BBB]` log lines.

## Beside Pizazz-CN

Both mods define the same keys and the later-loaded mod's text is used. Left alone, Pizazz-CN loads after this mod and its older text wins for the entries both have. The hidden optional dependency `(?) Pizazz-CN` in `fklua.toml` turns the order round, so this mod's text wins; it is inert without that mod. Both measured on 2.1.28 with a stand-in of that name, version and dependency list, carrying its file with three names marked.
