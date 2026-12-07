package form

// ValueCallableIsSafe exposes the protected valueCallableIsSafe() to FormBuilderTest, which
// calls it by reflection in PHP.
func (b *Builder) ValueCallableIsSafe(callable any) bool { return b.valueCallableIsSafe(callable) }
