// Hier sind alle [Event]'s in einem Package vereint.
package evt

import "fmt"

type Event interface {
	fmt.Stringer
	IsConsumed() bool
	Consume()
}
