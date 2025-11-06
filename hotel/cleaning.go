package hotel

type CleaningService struct{}

func (c *CleaningService) ScheduleCleaning(room string) string {
	return "Cleaning scheduled for " + room
}

func (c *CleaningService) RequestCleaning(room string) string {
	return "On-demand cleaning for " + room
}
