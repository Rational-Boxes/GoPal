// Package configtest holds helpers shared by the ported config storage tests (core/config
// and its sub-packages). It is not a Drupal package and only tests import it.
package configtest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RandomObject is (array) $this->getRandomGenerator()->object().
func RandomObject() *phparray.Array {
	out := phparray.New()
	for k, v := range utility.NewRandom().Object(4) {
		out.Set(k, v)
	}
	return out
}

// PHPArg evaluates the PHP expressions the data providers leave for run time.
func PHPArg(t *testing.T, v any) any {
	t.Helper()
	p, ok := v.(testkit.PHP)
	if !ok {
		return v
	}
	switch p.Source {
	case "Random::machineName()":
		return testkit.RandomMachineName(t, 8)
	case "(array) Random::getGenerator()->object()":
		return RandomObject()
	}
	t.Fatalf("unsupported PHP expression %q", p.Source)
	return nil
}

// CallStorage is call_user_func_array([$storage, $method], $arguments).
func CallStorage(ctx context.Context, s config.Storage, method string, args []any) (any, error) {
	str := func(i int) string { return testkit.ToStr(args[i]) }
	switch method {
	case "exists":
		return s.Exists(ctx, str(0))
	case "read":
		return s.Read(ctx, str(0))
	case "readMultiple":
		return s.ReadMultiple(ctx, testkit.ToStrings(args[0]))
	case "listAll":
		return s.ListAll(ctx, str(0))
	case "write":
		return s.Write(ctx, str(0), args[1].(*phparray.Array))
	case "delete":
		return s.Delete(ctx, str(0))
	case "rename":
		return s.Rename(ctx, str(0), str(1))
	case "deleteAll":
		return s.DeleteAll(ctx, str(0))
	}
	return nil, fmt.Errorf("unknown storage method %q", method)
}

// RandIntn is PHP's rand($min, $max).
func RandInt(min, max int) int { return min + rand.IntN(max-min+1) }

// Contents is every collection's objects in s, for comparing two storages: collection =>
// name => data.
func Contents(ctx context.Context, s config.Storage) (*phparray.Array, error) {
	collections, err := s.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, c := range append([]string{config.DefaultCollection}, collections...) {
		cs := s.CreateCollection(c)
		names, err := cs.ListAll(ctx, "")
		if err != nil {
			return nil, err
		}
		data, err := cs.ReadMultiple(ctx, names)
		if err != nil {
			return nil, err
		}
		if data.Len() > 0 {
			out.Set(c, data)
		}
	}
	return out, nil
}
