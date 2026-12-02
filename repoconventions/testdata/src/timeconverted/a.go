package timeconverted

import "clock"

type MutableState struct{}

func (*MutableState) Time() clock.Time { return clock.Time{} }

type ShardContext struct{}

func (ShardContext) Time() clock.Time { return clock.Time{} }

func ToPhysical(t clock.Time) clock.Time { return t }

func use(m *MutableState, s ShardContext) {
	_ = ToPhysical(m.Time()).Before(s.Time())
	_ = m.Time().Before(s.Time()) // want `combines a logical timestamp with a physical one`
}
