package style

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Pleasurecruise/purrch/app/assets"

	"github.com/Pleasurecruise/purrch/app/internal/act"
)

var spriteStyles = []string{"monthly-salary-cat", "clawd", "capoo"}

func TestBuiltinSprite(t *testing.T) {
	for _, id := range spriteStyles {
		s, err := Load(builtins(t), id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		set, err := s.Build(s.Colors())
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if len(set.Acts) != len(act.All()) {
			t.Errorf("builds %d of %d acts", len(set.Acts), len(act.All()))
		}
		if len(set.Fidgets) != len(s.Sprite.Fidgets) || len(set.Fidgets) == 0 {
			t.Errorf("builds %d fidgets", len(set.Fidgets))
		}
		if n := len(set.Acts[act.WalkLeft].Frames); n < 4 {
			t.Errorf("%s: walking plays %d frames", id, n)
		}
		for _, a := range act.All() {
			if want := len(s.Sprite.clip(a).Frames); want > 0 && len(set.Acts[a].Frames) != want {
				t.Errorf("%s: %s plays %d frames, want %d", id, a, len(set.Acts[a].Frames), want)
			}
		}
		idle := set.Poses[PoseIdle]
		b := idle.Bounds()
		if b.Y+b.H < spriteGround-1.5 || b.Y+b.H > spriteGround+0.5 {
			t.Errorf("idle stands at %.1f, want %v", b.Y+b.H, spriteGround)
		}
		if !idle.Hit(b.X+b.W/2, b.Y+b.H/2) || idle.Hit(1, 1) {
			t.Error("hit mask misses the body or covers the corner")
		}
		if tint, err := s.BuildTint("#DC2828"); tint != nil || err != nil {
			t.Errorf("builds a tint: %v", err)
		}
		if th, err := s.Thumbnail(); th == nil || err != nil {
			t.Errorf("thumbnail: %v", err)
		}
	}
}

func allActs(change func(cat act.Category, a act.Act) string) string {
	var groups []string
	n := 0
	for _, g := range act.Groups {
		var acts []string
		for _, a := range g.Acts {
			clip := distinct(n)
			n++
			if change != nil {
				clip = change(g.Category, a)
			}
			if clip != "" {
				acts = append(acts, `"`+string(a)+`":`+clip)
			}
		}
		groups = append(groups, `"`+string(g.Category)+`":{`+strings.Join(acts, ",")+`}`)
	}
	return strings.Join(groups, ",")
}

func distinct(n int) string {
	rows := []string{"idle", "running-right", "running-left", "failed", "waiting", "running", "review"}
	frames := []int{6, 8, 8, 8, 6, 6, 6}
	r, k := n%len(rows), n/len(rows)
	return fmt.Sprintf(`{"row":%q,"frames":[%d,%d]}`, rows[r], k%frames[r], k/frames[r])
}

func idleAs(clip string) func(act.Category, act.Act) string {
	n := 0
	return func(_ act.Category, a act.Act) string {
		n++
		if a == act.Idle {
			return clip
		}
		return distinct(n)
	}
}

func copySprite(t *testing.T, meta string) fstest.MapFS {
	t.Helper()
	sheet, err := fs.ReadFile(builtins(t), "monthly-salary-cat/desk.webp")
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"mine/style.json": {Data: []byte(meta)},
		"mine/a.webp":     {Data: sheet},
	}
}

func spriteMeta(sheets, acts string) string {
	return `{"id":"mine","name":"Mine","sprite":{"sheets":` + sheets + `,"acts":{` + acts + `}}}`
}

func TestSpriteContract(t *testing.T) {
	one := `{"a":{"file":"a.webp"}}`
	for _, c := range []struct{ name, meta string }{
		{"no sheets", spriteMeta(`{}`, allActs(nil))},
		{"act missing", spriteMeta(one, allActs(func(_ act.Category, a act.Act) string {
			if a == act.Paw {
				return ""
			}
			return distinct(0)
		}))},
		{"unknown act", spriteMeta(one, allActs(nil)+`,"life2":{"fly":{"row":"idle"}}`)},
		{"act in the wrong category", spriteMeta(one, strings.Replace(allActs(nil), `"agent":{`, `"agent":{"idle":{"row":"waving"},`, 1))},
		{"two acts on the same frames", spriteMeta(one, allActs(func(_ act.Category, a act.Act) string { return `{"row":"idle"}` }))},
		{"unknown row", spriteMeta(one, allActs(idleAs(`{"row":"dance"}`)))},
		{"frame out of row", spriteMeta(one, allActs(idleAs(`{"row":"waving","frames":[0,4]}`)))},
		{"look rows on a V1 sheet", spriteMeta(one, allActs(idleAs(`{"row":"look-left"}`)))},
		{"unknown sheet", spriteMeta(one, allActs(idleAs(`{"sheet":"b","row":"idle"}`)))},
		{"unknown prop", spriteMeta(one, allActs(idleAs(`{"row":"idle","prop":"umbrella"}`)))},
		{"paw count", spriteMeta(one, allActs(idleAs(`{"row":"waving","frames":[0,1,2],"paw":[[1,1],[2,2]]}`)))},
		{"paw outside the cell", spriteMeta(one, allActs(idleAs(`{"row":"waving","paw":[[300,10]]}`)))},
		{"sheet outside", spriteMeta(`{"a":{"file":"../a.webp"}}`, allActs(nil))},
		{"missing sheet", spriteMeta(`{"a":{"file":"b.webp"}}`, allActs(nil))},
		{"fit too large", spriteMeta(`{"a":{"file":"a.webp","fit":80}}`, allActs(nil))},
		{"like an unknown sheet", spriteMeta(`{"a":{"file":"a.webp"},"b":{"file":"a.webp","like":"c","rows":[{"name":"nap","frames":2,"ms":500}]}}`, allActs(nil))},
		{"like a like", spriteMeta(`{"a":{"file":"a.webp","like":"b"},"b":{"file":"a.webp","like":"a"}}`, allActs(nil))},
		{"row too long", spriteMeta(`{"a":{"file":"a.webp"},"b":{"file":"a.webp","like":"a","rows":[{"name":"nap","frames":9,"ms":500}]}}`, allActs(nil))},
		{"height without rows", spriteMeta(`{"a":{"file":"a.webp","height":300}}`, allActs(nil))},
		{"width too large", spriteMeta(`{"a":{"file":"a.webp"},"b":{"file":"a.webp","like":"a","width":900,"rows":[{"name":"nap","frames":2,"ms":500}]}}`, allActs(nil))},
		{"own rows, no idle, no like", spriteMeta(`{"a":{"file":"a.webp"},"b":{"file":"a.webp","rows":[{"name":"nap","frames":2,"ms":500}]}}`, allActs(nil))},
		{"more rows than the sheet", spriteMeta(`{"a":{"file":"a.webp"},"b":{"file":"a.webp","like":"a","rows":[`+tenRows()+`]}}`, allActs(nil))},
		{"colours", strings.Replace(spriteMeta(one, allActs(nil)), `"name":"Mine",`, `"name":"Mine","colors":{"fur":"#000000"},`, 1)},
	} {
		_, err := Load(copySprite(t, c.meta), "mine")
		var ce *ContractError
		if !errors.As(err, &ce) {
			t.Errorf("%s: got %v, want a contract error", c.name, err)
		}
	}
	if _, err := Load(copySprite(t, spriteMeta(one, allActs(nil))), "mine"); err != nil {
		t.Errorf("a sprite with every act refused: %v", err)
	}
	two := `{"a":{"file":"a.webp"},"b":{"file":"a.webp","like":"a","rows":[{"name":"nap","frames":2,"ms":500}]}}`
	s, err := Load(copySprite(t, spriteMeta(two, strings.ReplaceAll(allActs(idleAs(`{"sheet":"b","row":"nap","prop":"own"}`)), `{"row":`, `{"sheet":"a","row":`))), "mine")
	if err != nil {
		t.Fatalf("a sheet with its own rows refused: %v", err)
	}
	set, err := s.Build(s.Colors())
	if err != nil {
		t.Fatal(err)
	}
	if c := set.Acts[act.Idle]; len(c.Frames) != 2 || c.Step != 500*time.Millisecond || c.Prop != PropOwn {
		t.Errorf("own row builds %d frames at %v, prop %q", len(c.Frames), c.Step, c.Prop)
	}
	if s.sheets["b"].m != s.sheets["a"].m {
		t.Error("like does not share the scale")
	}
}

func TestBiggerCells(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 288*sheetCols, 248))
	for col := range 2 {
		draw.Draw(img, image.Rect(col*288+130, 200, col*288+160, 244), image.NewUniform(color.Black), image.Point{}, draw.Src)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	meta := spriteMeta(`{"a":{"file":"a.webp"},"b":{"file":"b.png","like":"a","width":288,"height":248,"rows":[{"name":"nap","frames":2,"ms":500}]}}`,
		strings.ReplaceAll(allActs(idleAs(`{"sheet":"b","row":"nap"}`)), `{"row":`, `{"sheet":"a","row":`))
	fsys := copySprite(t, meta)
	fsys["mine/b.png"] = &fstest.MapFile{Data: b.Bytes()}
	s, err := Load(fsys, "mine")
	if err != nil {
		t.Fatal(err)
	}
	a, big := s.sheets["a"].m, s.sheets["b"].m
	if big.unit != a.unit || big.x0 != a.x0-48*a.unit || big.y0 != a.y0-40*a.unit {
		t.Errorf("288x248 cells map to %+v, want %+v shifted by half the extra width and all the extra height", big, a)
	}
	short := strings.Replace(meta, `"height":248`, `"height":300`, 1)
	fsys = copySprite(t, short)
	fsys["mine/b.png"] = &fstest.MapFile{Data: b.Bytes()}
	if _, err := Load(fsys, "mine"); err == nil {
		t.Error("a sheet shorter than its cells loads")
	}
}

func tenRows() string {
	rows := make([]string, 10)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"name":"r%d","frames":1,"ms":100}`, i)
	}
	return strings.Join(rows, ",")
}

func TestBuiltinProps(t *testing.T) {
	sub, err := fs.Sub(assets.Props, "props")
	if err != nil {
		t.Fatal(err)
	}
	sets, err := LoadProps(sub)
	if err != nil {
		t.Fatal(err)
	}
	styles, _ := LoadAll(builtins(t), true)
	for _, s := range styles {
		if sets[s.Props] == nil {
			t.Errorf("%s names prop set %q, which doesn't exist", s.ID, s.Props)
		}
	}
	for name, set := range sets {
		for p, pr := range set {
			if pr.Art == nil || pr.W == 0 || pr.H == 0 {
				t.Errorf("%s/%s is empty", name, p)
			}
		}
	}
	if !sets["flat"]["thought-cloud"].LowLeft || sets["pixel"]["thought-cloud"].LowLeft {
		t.Error("thought cloud tails: flat should lean left, pixel right")
	}
}

func TestSpriteHeadSkipsMarks(t *testing.T) {
	s, err := Load(builtins(t), "clawd")
	if err != nil {
		t.Fatal(err)
	}
	set, err := s.Build(s.Colors())
	if err != nil {
		t.Fatal(err)
	}
	pose := set.Acts[act.Thinking].Frames[0]
	if h, b := pose.Head(), pose.Bounds(); h.Y <= b.Y+1 || h.W <= 0 {
		t.Errorf("clawd thinking head %+v takes in the THINK mark above it (%+v)", h, b)
	}
}
