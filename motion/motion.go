// Package motion provides declarative animation for Finite visuals.
//
// Animations attach to shapes and groups and materialize as SVG (SMIL).
// Stable element ids remain the bridge for a future JS side (e.g. GSAP)
// that can drive the same structure from the browser.
//
// Finite's job in Go is to emit a clear, animatable visual tree. Rich
// timeline choreography in the browser is complementary, not a replacement.
package motion

import (
	"fmt"
	"strings"
)

// RepeatForever is the SMIL value for endless repetition.
const RepeatForever = "indefinite"

// Anim is a single declarative animation on an attribute or transform.
type Anim struct {
	// Kind is "animate" or "animateTransform".
	Kind string

	// AttributeName is the SVG attribute (e.g. "opacity", "transform").
	AttributeName string

	// Type is used for animateTransform: "translate", "scale", "rotate", "skewX", "skewY".
	Type string

	From         string
	To           string
	Values       string // optional; overrides From/To when set (SMIL values list)
	Dur          string // e.g. "1s", "500ms"
	Begin        string // e.g. "0s", "click"
	RepeatCount  string // e.g. "1", "indefinite"
	Fill         string // "freeze" | "remove"
	CalcMode     string // "linear" | "paced" | "spline" | "discrete"
	KeyTimes     string
	KeySplines   string
	Additive     string // "replace" | "sum"
	Accumulate   string // "none" | "sum"
	TransformOrigin string // not SMIL; reserved for CSS emission later
}

// Option configures an Anim.
type Option func(*Anim)

// WithBegin sets when the animation starts.
func WithBegin(begin string) Option {
	return func(a *Anim) { a.Begin = begin }
}

// WithRepeat sets repeatCount ("indefinite" or a number string).
func WithRepeat(count string) Option {
	return func(a *Anim) { a.RepeatCount = count }
}

// WithFreeze keeps the final value after the animation ends.
func WithFreeze() Option {
	return func(a *Anim) { a.Fill = "freeze" }
}

// WithValues sets a SMIL values list (semicolon-separated).
func WithValues(values string) Option {
	return func(a *Anim) { a.Values = values }
}

// WithEasing sets calcMode/keySplines for spline easing (advanced).
func WithEasing(calcMode, keyTimes, keySplines string) Option {
	return func(a *Anim) {
		a.CalcMode = calcMode
		a.KeyTimes = keyTimes
		a.KeySplines = keySplines
	}
}

func applyOpts(a *Anim, opts []Option) *Anim {
	for _, opt := range opts {
		opt(a)
	}
	if a.Fill == "" {
		a.Fill = "freeze"
	}
	return a
}

// Opacity animates the opacity attribute from → to over dur.
func Opacity(from, to, dur string, opts ...Option) *Anim {
	return applyOpts(&Anim{
		Kind:          "animate",
		AttributeName: "opacity",
		From:          from,
		To:            to,
		Dur:           dur,
	}, opts)
}

// Rotate animates rotation (degrees) around (cx, cy).
// from/to are degree strings, e.g. "0", "360".
func Rotate(from, to, cx, cy, dur string, opts ...Option) *Anim {
	return applyOpts(&Anim{
		Kind:          "animateTransform",
		AttributeName: "transform",
		Type:          "rotate",
		From:          fmt.Sprintf("%s %s %s", from, cx, cy),
		To:            fmt.Sprintf("%s %s %s", to, cx, cy),
		Dur:           dur,
	}, opts)
}

// Translate animates a translation. from/to are "x y" pairs.
func Translate(from, to, dur string, opts ...Option) *Anim {
	return applyOpts(&Anim{
		Kind:          "animateTransform",
		AttributeName: "transform",
		Type:          "translate",
		From:          from,
		To:            to,
		Dur:           dur,
	}, opts)
}

// Scale animates scale. from/to are "sx sy" or a single factor string.
func Scale(from, to, dur string, opts ...Option) *Anim {
	return applyOpts(&Anim{
		Kind:          "animateTransform",
		AttributeName: "transform",
		Type:          "scale",
		From:          from,
		To:            to,
		Dur:           dur,
	}, opts)
}

// Attr animates an arbitrary presentation attribute (e.g. "r", "fill", "stroke-width").
func Attr(name, from, to, dur string, opts ...Option) *Anim {
	return applyOpts(&Anim{
		Kind:          "animate",
		AttributeName: name,
		From:          from,
		To:            to,
		Dur:           dur,
	}, opts)
}

// Render returns the SMIL element XML for this animation.
func (a *Anim) Render() string {
	if a == nil {
		return ""
	}
	var b strings.Builder
	tag := a.Kind
	if tag == "" {
		tag = "animate"
	}
	b.WriteString("<")
	b.WriteString(tag)
	if a.AttributeName != "" {
		b.WriteString(fmt.Sprintf(` attributeName="%s"`, a.AttributeName))
	}
	if a.Kind == "animateTransform" && a.Type != "" {
		b.WriteString(fmt.Sprintf(` type="%s"`, a.Type))
	}
	if a.Values != "" {
		b.WriteString(fmt.Sprintf(` values="%s"`, a.Values))
	} else {
		if a.From != "" {
			b.WriteString(fmt.Sprintf(` from="%s"`, a.From))
		}
		if a.To != "" {
			b.WriteString(fmt.Sprintf(` to="%s"`, a.To))
		}
	}
	if a.Dur != "" {
		b.WriteString(fmt.Sprintf(` dur="%s"`, a.Dur))
	}
	if a.Begin != "" {
		b.WriteString(fmt.Sprintf(` begin="%s"`, a.Begin))
	}
	if a.RepeatCount != "" {
		b.WriteString(fmt.Sprintf(` repeatCount="%s"`, a.RepeatCount))
	}
	if a.Fill != "" {
		b.WriteString(fmt.Sprintf(` fill="%s"`, a.Fill))
	}
	if a.CalcMode != "" {
		b.WriteString(fmt.Sprintf(` calcMode="%s"`, a.CalcMode))
	}
	if a.KeyTimes != "" {
		b.WriteString(fmt.Sprintf(` keyTimes="%s"`, a.KeyTimes))
	}
	if a.KeySplines != "" {
		b.WriteString(fmt.Sprintf(` keySplines="%s"`, a.KeySplines))
	}
	if a.Additive != "" {
		b.WriteString(fmt.Sprintf(` additive="%s"`, a.Additive))
	}
	if a.Accumulate != "" {
		b.WriteString(fmt.Sprintf(` accumulate="%s"`, a.Accumulate))
	}
	b.WriteString("/>")
	return b.String()
}

// RenderAll concatenates several animations.
func RenderAll(anims []*Anim) string {
	var b strings.Builder
	for _, a := range anims {
		if a == nil {
			continue
		}
		b.WriteString(a.Render())
	}
	return b.String()
}
