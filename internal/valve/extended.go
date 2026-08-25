package valve

import "bwt/internal/model"

func (c *Controller) CloseAll() error {
	c.mu.Lock()
	ids := make([]model.ValveID, 0, len(c.valves))
	for id := range c.valves {
		ids = append(ids, id)
	}
	c.mu.Unlock()
	for _, id := range ids {
		if err := c.Close(id); err != nil {
			return err
		}
	}
	return nil
}



func (c *Controller) ValveCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.valves)
}
