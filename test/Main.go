package maintest

import "os"

func testStdout() any {
	emitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	emitter.Any = os.Stdout
	return emitter
}

var Stdout = testStdout()
