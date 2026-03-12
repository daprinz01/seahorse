package enums

// MessageStatus - The status of the message
type MessageStatus int

// Declare related constants for each direction starting with index 1
const (
	NotSent MessageStatus = iota + 1
	Processing
	Sent
	Processed
)

// String - Get the string value of the message status
func (a MessageStatus) String() string {
	return [...]string{"Not Sent", "Processing", "Sent", "Processed"}[a-1]
}

// EnumIndex - Get the integer value of the message status
func (a MessageStatus) EnumIndex() int {
	return int(a)
}
