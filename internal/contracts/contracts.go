package contracts

// this here holds all interfaces that are used
// our middleground and only front facing communication

type Storage interface {
	Create() error
	Toggle() error
}
