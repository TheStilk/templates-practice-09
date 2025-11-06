package hotel

type EventManagementSystem struct{}

func (e *EventManagementSystem) BookConferenceRoom(event string) string {
	return "Conference room booked for " + event
}

func (e *EventManagementSystem) OrderEquipment(equipment string) string {
	return "Equipment ordered: " + equipment
}
