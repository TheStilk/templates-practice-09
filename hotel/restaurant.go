package hotel

type RestaurantSystem struct{}

func (r *RestaurantSystem) ReserveTable(guest string) string {
	return "Table reserved for " + guest
}

func (r *RestaurantSystem) OrderFood(order string) string {
	return "Food ordered: " + order
}

func (r *RestaurantSystem) CallTaxi(guest string) string {
	return "Taxi called for " + guest
}
