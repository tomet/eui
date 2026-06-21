// Hier sind alle [Event]'s in einem Package vereint.
package evt

type Event interface {
	IsConsumed() bool
	Consume()
}
