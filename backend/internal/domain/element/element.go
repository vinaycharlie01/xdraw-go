// Package element is the drawing itself: the shapes on the canvas, what they
// look like and how much room they take. It ports packages/element.
package element

import (
	"encoding/json"
	"math"
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
)

// Type is the kind of an element.
type Type string

// Element types.
const (
	Selection  Type = "selection"
	Rect       Type = "rectangle"
	StickyNote Type = "stickynote"
	Diamond    Type = "diamond"
	Ellipse    Type = "ellipse"
	Embeddable Type = "embeddable"
	Iframe     Type = "iframe"
	Image      Type = "image"
	Frame      Type = "frame"
	MagicFrame Type = "magicframe"
	Text       Type = "text"
	Line       Type = "line"
	Arrow      Type = "arrow"
	FreeDraw   Type = "freedraw"
)

// Element is one shape on the canvas. The fields after CustomData belong to
// the types named above them and are zero for the others.
type Element struct {
	ID              string          `json:"id"`
	Type            Type            `json:"type"`
	X               float64         `json:"x"`
	Y               float64         `json:"y"`
	Width           float64         `json:"width"`
	Height          float64         `json:"height"`
	Angle           geom.Radians    `json:"angle"`
	StrokeColor     string          `json:"strokeColor"`
	BackgroundColor string          `json:"backgroundColor"`
	FillStyle       string          `json:"fillStyle"`
	StrokeWidth     float64         `json:"strokeWidth"`
	StrokeStyle     string          `json:"strokeStyle"`
	Roughness       float64         `json:"roughness"`
	Opacity         float64         `json:"opacity"`
	GroupIDs        []string        `json:"groupIds"`
	FrameID         *string         `json:"frameId"`
	Index           *string         `json:"index"`
	Roundness       *Roundness      `json:"roundness"`
	Seed            float64         `json:"seed"`
	Version         float64         `json:"version"`
	VersionNonce    float64         `json:"versionNonce"`
	IsDeleted       bool            `json:"isDeleted"`
	BoundElements   []BoundElement  `json:"boundElements"`
	Updated         float64         `json:"updated"`
	Created         *float64        `json:"created"`
	Link            *string         `json:"link"`
	Locked          bool            `json:"locked"`
	CustomData      json.RawMessage `json:"customData,omitempty"`

	// sticky notes
	BaseHeight float64 `json:"baseHeight"`

	// ellipses; nil for a whole one
	Arc *Arc `json:"arc"`

	// images
	FileID *string    `json:"fileId"`
	Status string     `json:"status"`
	Scale  [2]float64 `json:"scale"`
	Crop   *Crop      `json:"crop"`

	// frames
	Name *string `json:"name"`

	// text
	FontSize      float64     `json:"fontSize"`
	FontFamily    font.Family `json:"fontFamily"`
	BaseFontSize  *float64    `json:"baseFontSize"`
	Text          string      `json:"text"`
	TextAlign     string      `json:"textAlign"`
	VerticalAlign string      `json:"verticalAlign"`
	ContainerID   *string     `json:"containerId"`
	OriginalText  string      `json:"originalText"`
	AutoResize    bool        `json:"autoResize"`
	LineHeight    float64     `json:"lineHeight"`
	LabelPosition *float64    `json:"labelPosition"`

	// lines, arrows and freedraw
	Points []geom.Point `json:"points"`

	// lines and arrows
	StartBinding   *Binding   `json:"startBinding"`
	EndBinding     *Binding   `json:"endBinding"`
	StartArrowhead *Arrowhead `json:"startArrowhead"`
	EndArrowhead   *Arrowhead `json:"endArrowhead"`

	// lines
	Polygon bool `json:"polygon"`

	// arrows
	Elbowed        bool           `json:"elbowed"`
	FixedSegments  []FixedSegment `json:"fixedSegments"`
	StartIsSpecial *bool          `json:"startIsSpecial"`
	EndIsSpecial   *bool          `json:"endIsSpecial"`

	// freedraw
	Pressures []float64 `json:"pressures"`
	// SimulatePressure derives the pressure from the speed. Nil, as in files of
	// older versions, does too, but starts from the recorded pressures.
	SimulatePressure *bool          `json:"simulatePressure"`
	StrokeOptions    *StrokeOptions `json:"strokeOptions"`
}

// RoundnessType is how corners are rounded.
type RoundnessType int

// Roundness types.
const (
	RoundLegacy       RoundnessType = 1
	RoundProportional RoundnessType = 2 // lines and diamonds
	RoundAdaptive     RoundnessType = 3 // a fixed radius, less on small shapes
)

// Roundness rounds the corners of an element.
type Roundness struct {
	Type  RoundnessType `json:"type"`
	Value *float64      `json:"value,omitempty"`
}

// BoundElement refers to an arrow or label attached to an element.
type BoundElement struct {
	ID   string `json:"id"`
	Type Type   `json:"type"`
}

// Arc cuts a wedge out of an ellipse: from Start over Sweep, clockwise.
type Arc struct {
	Start geom.Radians `json:"start"`
	Sweep geom.Radians `json:"sweep"`
}

// Crop is the visible part of an image, in the image's own pixels.
type Crop struct {
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	Width         float64 `json:"width"`
	Height        float64 `json:"height"`
	NaturalWidth  float64 `json:"naturalWidth"`
	NaturalHeight float64 `json:"naturalHeight"`
}

// Binding attaches the end of an arrow to an element.
type Binding struct {
	ElementID  string     `json:"elementId"`
	FixedPoint geom.Point `json:"fixedPoint"`
	Mode       string     `json:"mode"`
}

// FixedSegment is a part of an elbow arrow the user pinned.
type FixedSegment struct {
	Start geom.Point `json:"start"`
	End   geom.Point `json:"end"`
	Index int        `json:"index"`
}

// VariabilityConstant is the freedraw variability that ignores pressure.
const VariabilityConstant = "constant"

// StrokeOptions shape a freedraw stroke.
type StrokeOptions struct {
	Variability string   `json:"variability"`
	Streamline  *float64 `json:"streamline"`
}

// Fields that every element type has.
const (
	StrokeSolid  = "solid"
	StrokeDashed = "dashed"
	StrokeDotted = "dotted"

	transparent = "transparent"
)

// Roughness levels.
const (
	Architect  = 0
	Artist     = 1
	Cartoonist = 2
)

// IsLinear reports whether the element is a line or an arrow.
func (e *Element) IsLinear() bool { return e.Type == Line || e.Type == Arrow }

// IsElbowArrow reports whether the element is an arrow with right angles.
func (e *Element) IsElbowArrow() bool { return e.Type == Arrow && e.Elbowed }

// IsIframeLike reports whether the element shows a web page.
func (e *Element) IsIframeLike() bool { return e.Type == Iframe || e.Type == Embeddable }

// IsFrameLike reports whether the element groups others in a frame.
func (e *Element) IsFrameLike() bool { return e.Type == Frame || e.Type == MagicFrame }

// IsWedge reports whether the element is a part of an ellipse.
func (e *Element) IsWedge() bool {
	const tolerance = 1e-6 // a slit this narrow isn't drawn
	turn := math.Pi * 2
	return e.Type == Ellipse && e.Arc != nil && e.Arc.Sweep < turn-tolerance
}

// canRound reports whether the roundness of the type can be changed.
func (t Type) canRound() bool {
	switch t {
	case Rect, Iframe, Embeddable, Line, Diamond, StickyNote, Image:
		return true
	default: // the others need nothing here
	}
	return false
}

// Map finds elements by id.
type Map map[string]*Element

// NewMap indexes elements by id.
func NewMap(elements []*Element) Map {
	m := make(Map, len(elements))
	for _, e := range elements {
		m[e.ID] = e
	}
	return m
}

func (m Map) ref(id *string) *Element {
	if id == nil || *id == "" {
		return nil
	}
	return m[*id]
}

// BoundText returns the element's label, or nil.
func (m Map) BoundText(e *Element) *Element {
	for _, b := range e.BoundElements {
		if b.Type == Text {
			return m.ref(&b.ID)
		}
	}
	return nil
}

// Container returns the element a label belongs to, or nil.
func (m Map) Container(e *Element) *Element { return m.ref(e.ContainerID) }

// ContainingFrame returns the frame the element is in, or nil.
func (m Map) ContainingFrame(e *Element) *Element { return m.ref(e.FrameID) }

// IsFrameClippable reports whether frames cut the element off at their edges.
// Arrows and their labels aren't, so that they can connect elements across
// frames.
func (m Map) IsFrameClippable(e *Element) bool {
	if e.Type == Arrow {
		return false
	}
	if e.Type == Text {
		if c := m.Container(e); c != nil {
			return c.Type != Arrow
		}
	}
	return true
}

// loopDistance is how close a path's ends must be to count as closed.
const loopDistance = 8

// IsLoop reports whether the ends of a path meet at the given zoom.
func IsLoop(points []geom.Point, zoom float64) bool {
	return len(points) >= 3 && geom.Distance(points[0], points[len(points)-1]) <= loopDistance/zoom
}

// UncroppedSize is the size an image would have without its crop.
func (e *Element) UncroppedSize() (width, height float64) {
	if e.Crop == nil {
		return e.Width, e.Height
	}
	return e.Width / (e.Crop.Width / e.Crop.NaturalWidth), e.Height / (e.Crop.Height / e.Crop.NaturalHeight)
}

// FrameTitle is the name shown above a frame.
func (e *Element) FrameTitle() string {
	switch {
	case e.Name != nil:
		return *e.Name
	case e.Type == Frame:
		return "Frame"
	}
	return "AI Frame"
}

const (
	proportionalRadius = 0.25
	adaptiveRadius     = 32
)

// CornerRadius is the radius of a corner between sides of length x.
func (e *Element) CornerRadius(x float64) float64 {
	if e.Roundness == nil {
		return 0
	}
	switch e.Roundness.Type {
	case RoundProportional, RoundLegacy:
		return x * proportionalRadius
	case RoundAdaptive:
		fixed := float64(adaptiveRadius)
		if e.Roundness.Value != nil {
			fixed = *e.Roundness.Value
		}
		if x <= fixed/proportionalRadius {
			return x * proportionalRadius
		}
		return fixed
	}
	return 0
}

// Arrowhead is the marker at an end of an arrow.
type Arrowhead string

// Arrowheads.
const (
	HeadArrow               Arrowhead = "arrow"
	HeadBar                 Arrowhead = "bar"
	HeadCircle              Arrowhead = "circle"
	HeadCircleOutline       Arrowhead = "circle_outline"
	HeadTriangle            Arrowhead = "triangle"
	HeadTriangleOutline     Arrowhead = "triangle_outline"
	HeadDiamond             Arrowhead = "diamond"
	HeadDiamondOutline      Arrowhead = "diamond_outline"
	CardinalityOne          Arrowhead = "cardinality_one"
	CardinalityMany         Arrowhead = "cardinality_many"
	CardinalityOneOrMany    Arrowhead = "cardinality_one_or_many"
	CardinalityExactlyOne   Arrowhead = "cardinality_exactly_one"
	CardinalityZeroOrOne    Arrowhead = "cardinality_zero_or_one"
	CardinalityZeroOrMany   Arrowhead = "cardinality_zero_or_many"
	cardinalityMarkerPrefix           = "cardinality_"
)

func (a Arrowhead) isCardinality() bool {
	return strings.HasPrefix(string(a), cardinalityMarkerPrefix)
}

// Normalized replaces the names older versions used.
func (a Arrowhead) Normalized() Arrowhead {
	switch a {
	case "dot":
		return HeadCircle
	case "crowfoot_one":
		return CardinalityOne
	case "crowfoot_many":
		return CardinalityMany
	case "crowfoot_one_or_many":
		return CardinalityOneOrMany
	default: // the others need nothing here
	}
	return a
}
