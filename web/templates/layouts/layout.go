package layouts

// Site metadata shared by complete document responses. The canonical origin is
// the production Vercel domain; the social image is served from the embedded
// static filesystem and receives the same content version query as other
// static assets.
const (
	siteOrigin        = "https://etobechi.vercel.app"
	siteName          = "Tobechi"
	socialImagePath   = "/static/images/og-image.png"
	socialImageType   = "image/png"
	socialImageWidth  = "1448"
	socialImageHeight = "1086"
	socialImageAlt    = "Hand-drawn portrait of a person resting their face on their hand, wearing a yellow cross necklace."
)

func siteURL(path string) string {
	return siteOrigin + path
}

func socialImageURL(assetURL func(string) string) string {
	return siteURL(assetURL(socialImagePath))
}

// htmxConfig is intentionally restrictive. Indicator styles are provided by
// the compiled Tailwind stylesheet, and eval-based htmx features are disabled
// so the application can use a strict Content-Security-Policy. Error responses
// are swapped into the target so validation and server errors remain visible.
const htmxConfig = `{"includeIndicatorStyles":false,"allowEval":false,"responseHandling":[{"code":"204","swap":false},{"code":"[23]..","swap":true},{"code":"422","swap":true,"error":true},{"code":"[45]..","swap":true,"error":true},{"code":"...","swap":false}]}`
