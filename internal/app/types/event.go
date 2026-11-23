package types

type EventType string

const (
	EventProcessStart   EventType = "ProcessStart"
	EventProcessStop    EventType = "ProcessStop"
	EventProcessWarning EventType = "ProcessWarning"
	EventProcessConnect EventType = "ProcessConnect"
	EventTaskStart      EventType = "TaskStart"
	EventTaskStop       EventType = "TaskStop"
	EventAPIRequest     EventType = "APIRequest"
	EventPush           EventType = "PushRequest"
	EventClusterConnect EventType = "ClusterConnect"
)
