package keys

import "fmt"

func ExampleKey_WithCtrl() {
	fmt.Println(C.WithCtrl())
	fmt.Println(F10.WithAlt().WithCtrl().WithShift())
	// Output:
	// Ctrl-C
	// Shift-Ctrl-Alt-F10
}

func ExampleKey_Ctrl() {
	c := C
	fmt.Println(c.Ctrl())
	c = c.WithCtrl()
	fmt.Println(c.Ctrl())
	// Output:
	// false
	// true
}

func ExampleKey_HasModifiers() {
	f10 := F10
	fmt.Println(f10.HasModifiers())
	ctrlF10 := f10.WithCtrl()
	fmt.Println(ctrlF10.HasModifiers())
	// Output:
	// false
	// true
}

func ExampleKey_IsSome() {
	fmt.Println(NoKey.IsSome())
	fmt.Println(F10.IsSome())
	// Output:
	// false
	// true
}