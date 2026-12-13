package server

func BytesParsed(_ any) int64                    { return 0 }
func RawPacket(_ any) any                        { return nil }
func CloseAllConnectionsImpl(_ any)              {}
func CloseIdleConnectionsImpl(_ any)             {}
func HeadersTimeoutImpl(_ any) int64             { return 0 }
func SetHeadersTimeoutImpl(_ int64, _ any)       {}
func MaxHeadersCountImpl(_ any) int64            { return 0 }
func SetMaxHeadersCountImpl(_ int64, _ any)      {}
func RequestTimeoutImpl(_ any) float64           { return 0 }
func SetRequestTimeoutImpl(_ float64, _ any)     {}
func MaxRequestsPerSocketImpl(_ any) int64       { return 0 }
func SetMaxRequestsPerSocketImpl(_ int64, _ any) {}
func TimeoutImpl(_ any) float64                  { return 0 }
func SetTimeoutImpl(_ float64, _ any)            {}
func KeepAliveTimeoutImpl(_ any) float64         { return 0 }
func SetKeepAliveTimeoutImpl(_ float64, _ any)   {}
