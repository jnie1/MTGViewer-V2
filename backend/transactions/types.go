package transactions

import (
	"time"

	"github.com/google/uuid"
	"github.com/jnie1/MTGViewer-V2/cards"
)

type Groupable interface {
	Group() uuid.UUID
}

type LogRange struct {
	Start time.Time
	End   time.Time
}

type CardTransaction struct {
	GroupId     uuid.UUID `json:"groupId"`
	Time        time.Time `json:"time"`
	Total       int       `json:"total"`
	Description *string   `json:"description,omitempty"`
}

type LogGroup struct {
	GroupId     uuid.UUID
	Time        time.Time
	Description *string
}

type CardLogPreview struct {
	GroupId         uuid.UUID
	ScryfallId      uuid.UUID
	FromContainerId *int
	ToContainerId   *int
	Amount          int
}

func (log CardLogPreview) Group() uuid.UUID {
	return log.GroupId
}

func (log CardLogPreview) Scryfall() uuid.UUID {
	return log.ScryfallId
}

func (log CardLogPreview) Container() []int {
	var containers []int
	if log.FromContainerId != nil {
		containers = append(containers, *log.FromContainerId)
	}
	if log.ToContainerId != nil {
		containers = append(containers, *log.ToContainerId)
	}
	return containers
}

type CardTransfer struct {
	cards.CardImagePreview
	Delta           int  `json:"delta"`
	WithContainerId *int `json:"withContainerId,omitempty"`
}

type ContainerTransfers struct {
	ContainerId   int            `json:"containerId"`
	ContainerName string         `json:"containerName"`
	Total         int            `json:"total"`
	Cards         []CardTransfer `json:"cards"`
}

func ToGroupIds[G Groupable](groups []G) uuid.UUIDs {
	uniqIds := make(map[uuid.UUID]struct{})
	var v struct{}
	for _, grouper := range groups {
		uniqIds[grouper.Group()] = v
	}

	ids := make([]uuid.UUID, len(uniqIds))
	i := 0
	for id := range uniqIds {
		ids[i] = id
		i += 1
	}

	return ids
}
