package speaker

func (s *Speaker) Echo(from uint64, dst []int16) bool { return s.echo.Read(from, dst) }
