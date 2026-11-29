// Showcase — proves Finite’s main claims in one visual.
//
// Layers, paint, effects, motion, widgets, depth helpers, validate, a11y.
//
// Run: go run ./examples/showcase
package main

import (
	"fmt"
	"os"

	"github.com/dominionthedev/finite"
	"github.com/dominionthedev/finite/draw"
	"github.com/dominionthedev/finite/geom"
	"github.com/dominionthedev/finite/instance"
	"github.com/dominionthedev/finite/motion"
	"github.com/dominionthedev/finite/validate"
	"github.com/dominionthedev/finite/widget"
)

type chip struct{ label string }

func (c chip) Name() string { return "chip" }

func (c chip) Render() (string, error) {
	s := widget.NewScope(c.Name())
	gid := s.ID("g")
	bg, err := draw.NewRoundedRect(0, 0, 96, 28, 14,
		draw.FillGradient(draw.Linear(gid, "0%", "0%", "100%", "0%",
			draw.S("0%", "#6366f1", 1),
			draw.S("100%", "#a78bfa", 1),
		)),
		draw.Title(c.label),
	).Render()
	if err != nil {
		return "", fmt.Errorf("chip.Render: %w", err)
	}
	tx, err := draw.NewText(c.label, 48, 18,
		draw.FontSize(12),
		draw.FontWeight("600"),
		draw.TextFill("#f8fafc"),
		draw.Centered(),
	).Render()
	if err != nil {
		return "", fmt.Errorf("chip.Render: %w", err)
	}
	return "<g>" + bg + tx + "</g>", nil
}

func main() {
	visual := finite.New(960, 640).
		WithBackground("#0b0a14").
		WithTitle("Finite showcase").
		WithDescription("Layers, paint, effects, motion, widgets, and isometric depth in one visual.").
		WithRole("img")

	// Atmosphere
	visual.Layer("atmosphere").Add(
		draw.NewEllipse(480, 300, 420, 280,
			draw.FillGradient(draw.Radial("orb", "45%", "40%", "70%",
				draw.S("0%", "#ffffff", 0.06),
				draw.S("50%", "#7c3aed", 0.25),
				draw.S("100%", "#0b0a14", 0),
			)),
			draw.WithFilter(draw.Blur("orb-blur", 32)),
		),
	)

	// Pattern + clip
	visual.Layer("texture").Add(
		draw.NewRect(40, 40, 160, 160,
			draw.FillPattern(draw.PatternDots("dots", 12, 1.8, "#818cf8")),
			draw.WithClip(draw.ClipCircle("tex", 120, 120, 70)),
			draw.FillOpacity(0.55),
			draw.Title("Dotted texture"),
		),
	)

	// Stroke polish
	visual.Layer("chrome").Add(
		draw.NewPath(
			draw.NoFill(),
			draw.Stroke("#a78bfa", 2),
			draw.StrokeDash("8 6"),
			draw.StrokeLinecap("round"),
			draw.StrokeOpacity(0.7),
		).M(80, 560).L(880, 560),
	)

	// Hero mark with motion
	hero := draw.NewGroup(draw.GroupID("hero"))
	hero.Add(
		draw.NewCircle(0, 0, 56,
			draw.Fill("#a78bfa"),
			draw.WithFilter(draw.Glow("hero-glow", 10)),
			draw.Animate(
				motion.Opacity("0.85", "1", "1.4s", motion.WithRepeat(motion.RepeatForever)),
			),
			draw.Title("Hero orb"),
		),
		draw.NewCircle(0, 0, 28,
			draw.NoFill(),
			draw.Stroke("#f0abfc", 2),
			draw.Animate(
				motion.Rotate("0", "360", "0", "0", "8s", motion.WithRepeat(motion.RepeatForever)),
			),
		),
	)
	hero.Translate(480, 280)
	visual.Layer("content").Add(hero)

	visual.Layer("type").Add(
		draw.NewText("finite", 480, 380,
			draw.FontSize(48),
			draw.FontWeight("700"),
			draw.LetterSpacing(-2),
			draw.TextFillGradient(draw.Linear("title-g", "0%", "0%", "100%", "0%",
				draw.S("0%", "#c4b5fd", 1),
				draw.S("100%", "#f0abfc", 1),
			)),
			draw.Centered(),
		),
		draw.NewText("programmable visuals · svg medium", 480, 420,
			draw.FontSize(14),
			draw.TextFill("#64748b"),
			draw.Centered(),
		),
	)

	// Masked panel
	visual.Layer("panel").Add(
		draw.NewRoundedRect(700, 80, 200, 120, 16,
			draw.Fill("#1e1b2e"),
			draw.Stroke("#4c1d95", 1),
			draw.WithMask(draw.MaskRect("panel-mask", 700, 80, 200, 120, "#fff")),
			draw.Title("Info panel"),
		),
		draw.NewText("motion · layers · depth", 800, 145,
			draw.FontSize(12),
			draw.TextFill("#a5b4fc"),
			draw.Centered(),
		),
	)

	// Widget
	visual.Layer("ui").Add(
		instance.At(chip{label: "showcase"}, 40, 220, instance.WithScale(1)),
	)

	// Isometric tiles (geom depth)
	iso := draw.NewGroup(draw.GroupID("iso-board"))
	colors := []string{"#34d399", "#2dd4bf", "#22d3ee"}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			x, y := geom.IsoTile(float64(i), float64(j), 0, 48, 24)
			tile := draw.NewGroup(draw.GroupTransform(geom.Compose(
				geom.Translate(x, y),
				geom.Isometric(),
			)))
			tile.Add(draw.NewRect(0, 0, 28, 28, draw.Fill(colors[(i+j)%len(colors)]), draw.FillOpacity(0.9)))
			iso.Add(tile)
		}
	}
	iso.Translate(120, 480)
	visual.Layer("depth").Add(iso)

	report, err := validate.Document(visual)
	if err != nil {
		fmt.Fprintln(os.Stderr, "validate:", err)
		os.Exit(1)
	}
	if !report.Valid() {
		fmt.Fprintln(os.Stderr, report)
		os.Exit(1)
	}
	for _, w := range report.Warnings() {
		fmt.Println("warn:", w)
	}
	for _, i := range report.Infos() {
		fmt.Println("info:", i)
	}

	if err := visual.Export("showcase.svg"); err != nil {
		fmt.Fprintln(os.Stderr, "export:", err)
		os.Exit(1)
	}
	fmt.Println("✦ exported showcase.svg")
}
