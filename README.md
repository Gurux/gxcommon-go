# Gurux Common for Go

Shared media contracts, serial configuration, tracing, conversion helpers and bounded receive storage for Gurux transports.

Version 2 uses `github.com/Gurux/gxcommon-go/v2`. Update all Gurux media imports together. The original methods remain available within v2. Types imported from v1 and v2 have separate Go identities.

## Shared media lifecycle

GXNet and GXSerial embed `MediaBase`, the Go counterpart of C# GXMediaBase.
The existing Media interface remains available. ContextMedia adds OpenContext,
CloseContext, SendContext and ReceiveContext. Configure settings before opening.
Callbacks run inline. Return from the Open callback before waiting for a reply.
Always close an open medium. Serialize request/reply exchanges on each connection.

```go
scope := media.BeginSynchronous()
defer scope.Close()
if err := media.SendContext(ctx, request, ""); err != nil {
    return false, err
}
p := gxcommon.NewReceiveParameters[[]byte]()
p.EOP = []any{byte(0x7e), "\r\n"}
p.WaitTime = 5000
return media.ReceiveContext(ctx, p)
```

| Existing call | Preferred call on concrete media |
| --- | --- |
| GetSynchronous() and returned cleanup function | BeginSynchronous() and scope.Close() |
| SetEop / GetEop | SetEOP / EOP |
| GetName / GetMediaType / GetSettings | Name / MediaType / Settings |
| GetBytesSent / GetBytesReceived / GetTrace | BytesSent / BytesReceived / Trace |
| GXNet.GetTimeout | GXNet.Timeout |
| GetPortNames / GetBytesToRead / GetBytesToWrite | PortNames / BytesToRead / BytesToWrite |
| gxnet.NetworkTypeParse | gxnet.ParseNetworkType |

SetEOP frames asynchronous callbacks. ReceiveParameters.EOP applies to a
single buffered receive. The concrete transports also retain big-endian
fixed-width integer replies. JSONSettings and SetJSONSettings use the C#
property names. XML fragments and wrapped Net or Serial settings are accepted.

TCP servers use ActiveClients and Attach(address) to get a child connection
with its own buffer. Closing a child disconnects that client. For UDP replies
pass the event's SenderInfo() as the destination. GXSerial.StreamFactory
can supply a custom Transport. Native drivers support Windows, Linux and macOS.

## Development and publishing

Keep local workspaces out of published modules. Before v2.0.1 is published, use sibling checkouts in a local workspace with version-specific replacements for the unpublished dependencies. For example, from gxnet-go on a fresh checkout:

```sh
go work init . ../gxcommon-go ./example
go work edit -replace=github.com/Gurux/gxcommon-go/v2@v2.0.1=../gxcommon-go
go test ./... ./example/...
```

Release gxcommon-go first. Next release gxnet-go, gxserial-go and gxmqtt-go. Release gxterminal-go after gxserial-go, gxsms-go after gxterminal-go, and gxserial-bridge-go after both gxnet-go and gxserial-go. Workflows verify the source module path, resolve released checksums with GOWORK off, and start at v2.0.1.

Use `SetReceiveLimit` and `SetEnabled` while closed. `State` reports the current lifecycle phase. `AddListener` accepts a pointer implementing MediaListener. Callbacks run inline and may overlap across peers. Call `RemoveListener` to stop future delivery. Setting Accepted to false during Opening cancels the attempt.

For optional reconnection, run `media.RunReconnect(ctx, media, time.Second)` on a closed medium in a caller-owned goroutine. Cancel ctx to stop retries, including during backoff. Each new session has fresh storage. The library never automatically retries an application write.

## Buffered receives

`SynchronousMediaBase` is independent of concrete serial, TCP and other transports. Its zero value accepts data with a 4096-byte initial capacity and a 16 MiB unread limit. Use `NewSynchronousMediaBase(initial, maximum)` for explicit capacities. Transport implementations call `Open`, `AppendData`, `SetException` and `Close` with their connection lifecycle.

```go
var buffer gxcommon.SynchronousMediaBase
buffer.Open()
defer buffer.Close()

// Normally called by the transport's receive loop; AppendData copies input.
if err := buffer.AppendData([]byte("reply\r\n"), 0, 7); err != nil {
    return err
}
p := gxcommon.NewReceiveParameters[string]()
p.EOP = []byte("\r\n")
p.WaitTime = 1000
ok, err := buffer.ReceiveContext(ctx, p)
```

- Receives are FIFO. Finite `WaitTime` includes queue time; zero polls and -1 waits indefinitely.
- `[]byte` EOP is one pattern. `[]any` contains alternatives, such as `[]any{[]byte("\r\n"), byte(0x7E)}`. Numeric EOPs use big-endian conversion with their Go type widths.
- With EOP, `Count` is the minimum packet length including the terminator. The earliest valid alternative ends the packet.
- New data appends to an existing byte-slice or UTF-8 string `Reply`. Returning reply bytes resets `Count`.
- `Peek` leaves bytes unread. `AllData` returns all available bytes on success and may return partial bytes with `false` on an active reader's timeout. A queued timeout never consumes bytes.
- Context cancellation returns `ctx.Err()` and preserves unread bytes. Close, Open and Reset invalidate pending operations without partial replies. Old readers cannot consume a reopened connection's data.
- A completed packet remains completed when the connection immediately closes. Stored transport failures are delivered as their original errors; Open clears the error.
- Source, unread snapshots and returned reply buffers do not alias each other. Capacity rejection and conversion failures preserve unread storage.
- A receive exclusively owns its parameters until return. The buffer is concurrency-safe and must not be copied after use.

`ContextMedia` is an optional interface for concrete transports, corresponding to Java's asynchronous contract. Go uses blocking methods with `context.Context` in caller-owned goroutines. It does not mechanically wrap Java futures. Enable buffering with `BeginSynchronous` before transmitting a request and close the returned scope after the whole exchange. `MediaSync` provides idempotent scope counting; applications still serialize exchanges on one connection.

## Java-to-Go mapping

| Java functionality | Go counterpart |
| --- | --- |
| SynchronousMediaBase / GXSynchronousMediaBase | SynchronousMediaBase |
| receive / receiveAsync | Receive / ReceiveContext |
| appendData | AppendData |
| getReceivedSize / getReceivedData | Count / Data |
| resetReceivedSize | Reset |
| open / close / setException / getException | Open / Close / SetException / Exception |
| getTrace / setTrace | Trace / SetTrace |
| resetLastPosition / setReceived | Automatic search tracking and append notifications |
| getSync | Internal mutex; no external lock is required or exposed |
| GuruxCommon / GXCommon static helpers | Package functions |
| bytesToHex / hexToBytes | BytesToHex (or ToHex) / HexToBytes |
| getHighByte / getLowByte | HighByte / LowByte |
| indexOf | IndexOf; end offset is exclusive |
| getAsByteArray / byteArrayToObject | GetAsByteArray / ByteArrayToObject |
| CommandLineParameter / GXCmdParameter | CommandLineParameter |
| getParameters | GetParameters |
| IGXMedia | Media (alias of existing IGXMedia) |
| IGXAsyncMedia | ContextMedia |
| IGXMedia2 | MediaTiming |
| configurable-settings mask | ConfigurableMedia |
| IGXMediaListener | MediaListener / ObservableMedia |
| PropertyChangedEventArgs | PropertyChangedEventArgs |
| ReceiveEventArgs / TraceEventArgs | Existing event types, plus setters and trace DataToString |
| AutoResetEvent | AutoResetEvent; WaitContext uses zero to poll and -1 for an infinite wait |
| MediaSync / GXSync | MediaSync and explicit SynchronousScope.Close |
| gurux.io.Handshake | Handshake and its four modes |
| BaudRate / Parity / StopBits / trace and state enums | Existing Go enum types and values |

Java Swing property dialogs and JNI native serial-port bindings are platform-specific adapters, not part of this transport-independent Go module. Concrete Go media own OS resources and optional UI. JVM finalizers are replaced by explicit scope closure; Java compatibility class names and reflection shims are unnecessary in a new Go API. Listener registration and timing/configuration remain optional contracts rather than requirements imposed on existing media.

Go conversion helpers retain their existing numeric widths and supported types: use `int16` for Java Short, `int32` for Java Integer and `int64` for Java Long. Go `int` and `uint` retain the existing eight-byte serialization. Use `byte` for a single-byte character terminator. Existing conversion helpers also support unsigned values; signed `int8` is now supported consistently.

Malformed hex or command-line input returns Go errors rather than reproducing Java indexing errors or silent truncation. Hex input permits whitespace between digits. Missing required command-line values are recorded with `Missing`. Added diagnostic messages use the existing package locale, with Finnish translations and English fallback.

## Compatible naming

| Existing name (retained, deprecated) | Preferred name |
| --- | --- |
| IGXMedia | Media |
| TraceTypes / TraceTypesSent, Received, Error, Warning, Info | TraceType / corresponding TraceType constants |
| GetType | TypeOf |
| BytesToAny2 | BytesToValue |
| BaudRateParse | ParseBaudRate |
| ParityParse | ParseParity |
| StopBitsParse | ParseStopBits |
| MediaStateParse | ParseMediaState |
| TraceLevelParse | ParseTraceLevel |
| TraceTypesParse | ParseTraceType |
| AllBaudrate | AllBaudRates |
| AllParity | AllParities |
| AllMediaState | AllMediaStates |
| AllTraceLevel | AllTraceLevels |

Type aliases retain the original type identity and reflection names. Existing interface methods such as `GetName`, `GetSettings` and `SetEop` remain unchanged so external media continue to satisfy `IGXMedia`. Existing exported struct fields, event formatting, enum values and serialization remain unchanged.

## Validation

Run `go test ./...`, `go vet ./...`, `go build ./...` and, with a supported CGO toolchain, `go test -race ./...`. Hardware and actual platform I/O require verification in the concrete media packages.

