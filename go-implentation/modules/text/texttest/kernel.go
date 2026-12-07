// Package texttest is a kernel for the text module's kernel tests: FieldKernelTestBase's
// kernel (modules/field/fieldtest) with the filter module attached (filtertest) and the text
// module's field types.
package texttest

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter/filtertest"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text"
)

// Kernel is the text test kernel.
type Kernel struct {
	*fieldtest.Kernel
	// Filter is the filter module's part of the kernel (the same entity test kernel).
	Filter *filtertest.Kernel
	// Summary is the Drupal\text\TextSummary service.
	Summary *text.TextSummary
}

// NewKernel builds the kernel with $modules (filter and text are always enabled). bare is
// KernelTestBase (no entity schema installed); otherwise FieldKernelTestBase::setUp().
func NewKernel(t testing.TB, modules []string, bare bool) *Kernel {
	t.Helper()
	extra := filtertest.EntityTypes(t, modules)
	var fk *fieldtest.Kernel
	if bare {
		fk = fieldtest.NewBareKernel(t, extra...)
	} else {
		fk = fieldtest.NewKernel(t, extra...)
	}
	// The text module's field types join the field test kernel's.
	fk.FieldTypes.PluginManager().Discovery = plugin.NewAttributeClassDiscovery(field.FieldTypePluginSubdir,
		[]string{field.CoreNamespace, fieldtest.EntityTestNamespace, fieldtest.Namespace, text.Namespace})
	fk.FieldTypes.ClearCachedDefinitions()
	k := &Kernel{Kernel: fk}
	k.Filter = filtertest.Attach(fk.Kernel, append([]string{"text"}, modules...))
	if services, ok := fk.TypedData.Container.(validation.ServiceMap); ok {
		services[text.ServiceRenderer] = k.Filter.Renderer
	}
	k.Summary = &text.TextSummary{EntityTypes: fk.EntityTypes}
	fk.Services.Extra[text.ServiceTextSummary] = k.Summary
	text.SampleFallbackFormat = func() any {
		id, err := k.Filter.FormatRepository.FallbackFormatID(fk.Ctx)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	return k
}
