package newsletter

import _ "embed"

// imdbLogo is the IMDb rating badge. It ships as an image because Gmail's
// dark mode recolours text: black on yellow either vanished into the
// yellow or turned white.
//
//go:embed assets/imdb.png
var imdbLogo []byte

const imdbLogoRef = "static:imdb"

// staticImages are images built into the server. They are embedded without
// a fetch and do not count against the artwork limit.
var staticImages = map[string]EmbeddedImage{
	imdbLogoRef: {ContentType: "image/png", Data: imdbLogo},
}
