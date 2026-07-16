package kafka

type Topic struct {
	Name      string
	Partition int
	Replicas  int
}

const TopicUserEvents = "auth.events"

var Topics = []Topic{
	{
		Name:      TopicUserEvents,
		Partition: 3,
		Replicas:  1,
	},
}
