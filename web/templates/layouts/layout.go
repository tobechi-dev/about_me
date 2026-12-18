package layouts

// htmxConfig is intentionally restrictive. Indicator styles are provided by
// the compiled Tailwind stylesheet, and eval-based htmx features are disabled
// so the application can use a strict Content-Security-Policy. Error responses
// are swapped into the target so validation and server errors remain visible.
const htmxConfig = `{"includeIndicatorStyles":false,"allowEval":false,"responseHandling":[{"code":"204","swap":false},{"code":"[23]..","swap":true},{"code":"422","swap":true,"error":true},{"code":"[45]..","swap":true,"error":true},{"code":"...","swap":false}]}`
