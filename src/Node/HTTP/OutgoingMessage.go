package outgoingmessage

func AddTrailersImpl(_ any, _ any)                  {}
func AppendHeaderImpl(_ string, _ string, _ any)    {}
func AppendHeadersImpl(_ string, _ []string, _ any) {}
func FlushHeadersImpl(_ any)                        {}
func GetHeaderImpl(_ string, _ any) any             { return nil }
func GetHeaderNamesImpl(_ string, _ any) []string   { return []string{} }
func GetHeadersImpl(_ any) map[string]any           { return map[string]any{} }
func HasHeaderImpl(_ string, _ any) bool            { return false }
func HeadersSentImpl(_ any) bool                    { return false }
func RemoveHeaderImpl(_ string, _ any)              {}
func SetHeaderImpl(_ string, _ string, _ any)       {}
func SetHeaderArrImpl(_ string, _ []string, _ any)  {}
func SetTimeoutImpl(_ float64, _ any)               {}
func SocketImpl(_ any) any                          { return nil }
