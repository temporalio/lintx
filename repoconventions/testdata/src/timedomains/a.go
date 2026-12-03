package timedomains

import "clock"

type MutableState struct{ Now clock.Time }

func (*MutableState) Time() clock.Time { return clock.Time{} }

type ShardContext struct{}

func (ShardContext) Time() clock.Time { return clock.Time{} }

func ToPhysical(t clock.Time) clock.Time { return t }

func other() clock.Time { return clock.Time{} }

func use(m *MutableState, s ShardContext, then clock.Time) {
	_ = m.Time().Sub(s.Time()) // want `combines a logical timestamp with a physical one without converting`
	_ = m.Time().Before(then)
	_ = s.Now().After(m.Now)     // want `combines a physical timestamp with a logical one`
	_ = m.Now.After(s.Time())    // want `combines a logical timestamp with a physical one`
	_ = s.Time().Equal(m.Time()) // want `combines a physical timestamp with a logical one`
	_ = m.Time().Equal(m.Time())
	_ = m.Time().Unix() < s.Time().Unix()                 // want `combines a logical timestamp with a physical one`
	_ = m.Time().Unix() < m.Time().Unix()+s.Time().Unix() // want `combines a logical timestamp with a physical one`
	_ = m.Time().Unix() * s.Time().Unix()
	_ = ToPhysical(m.Time()).Before(s.Time()) // want `combines a logical timestamp with a physical one`
	_ = s.Time().Format("x")
	_ = s.Time().AddDate(0, 0, 1)
	_ = other().Before(then)
	_ = clock.Since(then)
	_ = then.Before(clock.Now())
	_ = func() clock.Time { return then }().Before(then)
}

func (ShardContext) Now() clock.Time { return clock.Time{} }
