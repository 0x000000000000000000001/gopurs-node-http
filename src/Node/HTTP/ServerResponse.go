package serverresponse

func Req(_ any) any                                           { return nil }
func SendDateImpl(_ any) bool                                 { return true }
func SetSendDateImpl(_ bool, _ any)                           {}
func StatusCodeImpl(_ any) int64                              { return 200 }
func SetStatusCodeImpl(_ int64, _ any)                        {}
func StatusMessageImpl(_ any) string                          { return "" }
func SetStatusMessageImpl(_ string, _ any)                    {}
func StrictContentLengthImpl(_ any) bool                      { return false }
func SetStrictContentLengthImpl(_ bool, _ any)                {}
func WriteEarlyHintsImpl(_ any, _ any)                        {}
func WriteEarlyHintsCbImpl(_ any, _ any, _ any)               {}
func WriteHeadImpl(_ int64, _ any)                            {}
func WriteHeadMsgImpl(_ int64, _ string, _ any)               {}
func WriteHeadHeadersImpl(_ int64, _ any, _ any)              {}
func WriteHeadMsgHeadersImpl(_ int64, _ string, _ any, _ any) {}
func WriteProcessingImpl(_ any)                               {}
