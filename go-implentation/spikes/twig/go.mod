module github.com/Rational-Boxes/GoPal/go-implentation/spikes/twig

go 1.27

toolchain go1.27.4

require github.com/shopspring/decimal v1.3.1 // indirect

// Zahgon/Twig declares itself as github.com/twigphp/twig in its go.mod.
replace github.com/twigphp/twig => github.com/Zahgon/Twig v0.0.0-20261023063000-be8427e54f91

require (
	github.com/Rational-Boxes/GoPal/go-implentation v0.0.0
	github.com/twigphp/twig v0.0.0-20261023063000-be8427e54f91
	github.com/tyler-sommer/stick v1.0.11
)

replace github.com/Rational-Boxes/GoPal/go-implentation => ../..
