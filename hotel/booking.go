package hotel

type RoomBookingSystem struct{}

func (r *RoomBookingSystem) BookRoom(guest string) string {
	return "Room booked for " + guest
}

func (r *RoomBookingSystem) CancelBooking(guest string) string {
	return "Booking canceled for " + guest
}

func (r *RoomBookingSystem) CheckAvailability() bool {
	return true
}
