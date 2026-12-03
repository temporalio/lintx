package clock

type Time struct{}

func (Time) Sub(Time) int               { return 0 }
func (Time) Before(Time) bool           { return false }
func (Time) After(Time) bool            { return false }
func (Time) Equal(Time) bool            { return false }
func (Time) Compare(Time) int           { return 0 }
func (Time) Unix() int                  { return 0 }
func (Time) Format(string) string       { return "" }
func (Time) AddDate(int, int, int) Time { return Time{} }

func Now() Time      { return Time{} }
func Since(Time) int { return 0 }
