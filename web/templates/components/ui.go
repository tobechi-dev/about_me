package components

import "github.com/a-h/templ"

// ContainerWidth selects the maximum line length a Container allows.
type ContainerWidth string

const (
	ContainerContent ContainerWidth = "content"
	ContainerReading ContainerWidth = "reading"
	ContainerWide    ContainerWidth = "wide"
)

func containerClass(width ContainerWidth) string {
	switch width {
	case ContainerReading:
		return "container-page container-reading"
	case ContainerWide:
		return "container-page container-wide"
	default:
		return "container-page container-content"
	}
}

// SectionHeadingProps describes a section heading. Level 3 renders an h3;
// every other value renders an h2 so page-level hierarchy stays predictable.
type SectionHeadingProps struct {
	Label       string
	Title       string
	Description string
	ID          string
	Level       int
}

// ButtonVariant selects the visual emphasis of a Button.
type ButtonVariant string

const (
	ButtonPrimary   ButtonVariant = "primary"
	ButtonSecondary ButtonVariant = "secondary"
)

// ButtonProps describes a link-styled or button-styled action. Href renders an
// anchor; leaving Href empty renders a native button.
type ButtonProps struct {
	Label    string
	Href     string
	Type     string
	Variant  ButtonVariant
	Disabled bool
	Attrs    templ.Attributes
}

func buttonClass(props ButtonProps) string {
	if props.Variant == ButtonSecondary {
		return "btn btn-secondary"
	}
	return "btn btn-primary"
}

func buttonType(value string) string {
	if value == "" {
		return "button"
	}
	return value
}

// BadgeTone selects a status treatment. The label always carries the meaning;
// the dot is decorative and never the only signal.
type BadgeTone string

const (
	BadgeNeutral BadgeTone = "neutral"
	BadgeSuccess BadgeTone = "success"
	BadgeWarning BadgeTone = "warning"
	BadgeError   BadgeTone = "error"
)

func badgeClass(tone BadgeTone) string {
	switch tone {
	case BadgeSuccess:
		return "badge-success"
	case BadgeWarning:
		return "badge-warning"
	case BadgeError:
		return "badge-error"
	default:
		return "badge-neutral"
	}
}

// SurfaceTone selects a surface treatment. Dark is an intentional contrast
// surface inside the light-first page, not a theme switch.
type SurfaceTone string

const (
	SurfaceDefault SurfaceTone = "default"
	SurfaceRaised  SurfaceTone = "raised"
	SurfaceSunken  SurfaceTone = "sunken"
	SurfaceDark    SurfaceTone = "dark"
)

func surfaceClass(tone SurfaceTone) string {
	switch tone {
	case SurfaceRaised:
		return "surface surface-raised"
	case SurfaceSunken:
		return "surface surface-sunken"
	case SurfaceDark:
		return "surface surface-dark"
	default:
		return "surface"
	}
}

// MetadataItem is one label/value pair in a MetadataRow.
type MetadataItem struct {
	Label string
	Value string
}
