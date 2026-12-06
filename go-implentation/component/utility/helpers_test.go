package utility_test

import "github.com/Rational-Boxes/GoPal/go-implentation/component/utility"

// randomName is $random->name($length, TRUE) inside a data provider, where PHP would let a
// \RuntimeException abort the run.
func randomName(r *utility.Random, length int) string {
	name, err := r.Name(length, true)
	if err != nil {
		panic(err)
	}
	return name
}
