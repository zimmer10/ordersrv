package kafka

import (
	"encoding/json"
	"fmt"

	"github.com/zimmer10/ordersrv/internal/model"
)

// парсит JSON в model.Order (глубокую валидацию оставляем хендлеру)
type Processor struct{}

func NewProcessor() *Processor { return &Processor{} }

//  декодирует payload и проверяет ключевые поля
func (p *Processor) ProcessMessage(data []byte) (*model.Order, error) {
	var o model.Order
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}
	if o.OrderUID == "" {
		return nil, fmt.Errorf("order_uid is required")
	}
	if o.TrackNumber == "" {
		return nil, fmt.Errorf("track_number is required")
	}
	return &o, nil
}
