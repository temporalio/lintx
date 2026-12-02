module example.com/mainmod

go 1.27

require (
	example.com/dep v1.0.0
	example.com/third v1.0.0
)

replace (
	example.com/dep => ./dep
	example.com/third => ./third
)
