package geo

import "fmt"

func ExamplePoint_String() {
	fmt.Println(PointAt(10, 20).String())

	// Output:
	// @10,20
}
