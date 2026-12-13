package clientrequest

func Path(_ any) string                               { return "" }
func Method(_ any) string                             { return "" }
func Host(_ any) string                               { return "" }
func Protocol(_ any) string                           { return "" }
func ReusedSocket(_ any) bool                         { return false }
func SetNoDelayImpl(_ bool, _ any)                    {}
func SetSocketKeepAliveImpl(_ bool, _ float64, _ any) {}
func SetTimeoutImpl(_ float64, _ any)                 {}
