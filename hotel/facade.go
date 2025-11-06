package hotel

type HotelFacade struct {
	booking    *RoomBookingSystem
	restaurant *RestaurantSystem
	events     *EventManagementSystem
	cleaning   *CleaningService
}

func NewHotelFacade() *HotelFacade {
	return &HotelFacade{
		booking:    &RoomBookingSystem{},
		restaurant: &RestaurantSystem{},
		events:     &EventManagementSystem{},
		cleaning:   &CleaningService{},
	}
}

func (h *HotelFacade) BookStay(guest, room, food string) []string {
	return []string{
		h.booking.BookRoom(guest),
		h.restaurant.OrderFood(food),
		h.cleaning.ScheduleCleaning(room),
	}
}

func (h *HotelFacade) OrganizeEvent(event, equipment, room string) []string {
	return []string{
		h.events.BookConferenceRoom(event),
		h.events.OrderEquipment(equipment),
		h.booking.BookRoom(room),
	}
}

func (h *HotelFacade) DineIn(guest string) []string {
	return []string{
		h.restaurant.ReserveTable(guest),
		h.restaurant.CallTaxi(guest),
	}
}

func (h *HotelFacade) CancelRoomBooking(guest string) string {
	return h.booking.CancelBooking(guest)
}

func (h *HotelFacade) RequestRoomCleaning(room string) string {
	return h.cleaning.RequestCleaning(room)
}
