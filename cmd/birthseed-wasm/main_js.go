//go:build js && wasm

package main

import (
	"context"
	"fmt"
	"syscall/js"
)

func main() {
	ctx := context.Background()
	bridge, err := NewDemoBridge(ctx, 20260501, "en", DemoMaxTicks)
	if err != nil {
		js.Global().Set("birthseedWasmError", err.Error())
		return
	}

	rpcFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 {
			return `{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"missing JSON-RPC payload"}}`
		}
		return bridge.HandleJSON(ctx, args[0].String())
	})
	defer rpcFn.Release()

	js.Global().Set("birthseedWasmRPC", rpcFn)
	js.Global().Set("birthseedWasmMaxTicks", int(bridge.MaxTicks()))
	js.Global().Set("birthseedWasmReady", true)
	fmt.Printf("birthseed-wasm initialized (demo cap: %d ticks)\n", bridge.MaxTicks())

	select {}
}
