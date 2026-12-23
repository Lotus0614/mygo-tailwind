package tailwind_test

import (
	"testing"

	tw "github.com/Lotus0614/mygo-tailwind"
	s "github.com/egoist/mygo/style"
)

func TestPublicFacade(t *testing.T) {
	r := s.Resolve(tw.Class("p-4 rounded-2xl bg-white"))
	if got := r.Padding().Top; got != 16 {
		t.Errorf("Class p-4 padding = %v, want 16", got)
	}
	if got := r.Radius(); got != 16 {
		t.Errorf("Class rounded-2xl radius = %v, want 16", got)
	}
	if got := r.Background(); got != s.Hex("#FFFFFF") {
		t.Errorf("Class bg-white = %v, want white", got)
	}
	if got := len(tw.Attrs("p-4", "gap-2")); got != 2 {
		t.Errorf("Attrs length = %d, want 2", got)
	}
	if _, err := tw.Parse("not-a-real-class"); err == nil {
		t.Errorf("Parse should reject unknown classes")
	}
	if got := tw.Join("p-4", "", " gap-2 "); got != "p-4 gap-2" {
		t.Errorf("Join = %q, want p-4 gap-2", got)
	}
	if tw.If(false, "p-4") != "" || tw.IfElse(true, "a", "b") != "a" {
		t.Errorf("If / IfElse returned unexpected values")
	}
	if tw.Plugin.Name != "tailwind" {
		t.Errorf("Plugin.Name = %q, want tailwind", tw.Plugin.Name)
	}

	theme := tw.DefaultTheme().WithColors(map[string]s.Color{"brand": s.Hex("#123456")})
	eng := tw.New(tw.Config{Theme: theme})
	if err := eng.Register("tint-{n}", func(ctx tw.UtilityContext, args map[string]string) (s.Attr, error) {
		v, err := ctx.Number(args["n"])
		if err != nil {
			return s.Attr{}, err
		}
		return s.Radius(v), nil
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := eng.RegisterClasses("card", "p-3 bg-brand"); err != nil {
		t.Fatalf("RegisterClasses: %v", err)
	}
	r = s.Resolve(eng.Class("card tint-18"))
	if got := r.Padding().Top; got != 12 {
		t.Errorf("card padding = %v, want 12", got)
	}
	if got := r.Background(); got != s.Hex("#123456") {
		t.Errorf("bg-brand = %v, want #123456", got)
	}
	if got := r.Radius(); got != 18 {
		t.Errorf("tint-18 radius = %v, want 18", got)
	}

	if err := eng.Register("bad-{n}", func(ctx tw.UtilityContext, args map[string]string) (s.Attr, error) {
		return ctx.Class("not-a-real-class")
	}); err != nil {
		t.Fatalf("Register nested: %v", err)
	}
	if _, err := eng.Parse("bad-1"); err == nil {
		t.Errorf("nested invalid class should return an error")
	}
}
