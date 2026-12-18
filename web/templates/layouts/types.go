package layouts

import "github.com/a-h/templ"

// Component is the type of renderable Templ fragments accepted by the layout.
// It is declared here so the Templ source does not need to import the templ
// runtime explicitly (the generator adds that import itself).
type Component = templ.Component
