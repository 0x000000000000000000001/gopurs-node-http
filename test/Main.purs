module Test.Main where

import Prelude

import Data.Either (Either(..))
import Data.Foldable (foldMap, for_)
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)
import Effect.Aff (Aff, launchAff_, makeAff, nonCanceler, runAff_)
import Effect.Class (liftEffect)
import Effect.Console (log, logShow)
import Effect.Console as Console
import Effect.Exception (error, message)
import Effect.Ref as Ref
import Effect.Uncurried (EffectFn2)
import Foreign.Object (lookup)
import Node.Buffer as Buffer
import Node.Encoding (Encoding(..))
import Node.EventEmitter (on_, once, once_)
import Node.HTTP as HTTP
import Node.HTTP.ClientRequest as Client
import Node.HTTP.IncomingMessage as IM
import Node.HTTP.OutgoingMessage as OM
import Node.HTTP.Server (closeAllConnections)
import Node.HTTP.Server as Server
import Node.HTTP.ServerResponse as ServerResponse
import Node.HTTP.Types (HttpServer', IMServer, IncomingMessage, ServerResponse)
import Node.HTTPS as HTTPS
import Node.Net.Server (listenTcp)
import Node.Net.Server as NetServer
import Node.Net.Socket as Socket
import Node.Process as Process
import Node.Stream (Writable, end, pipe)
import Node.Stream as Stream
import Partial.Unsafe (unsafeCrashWith)
import Unsafe.Coerce (unsafeCoerce)

foreign import setTimeoutImpl :: EffectFn2 Int (Effect Unit) Unit

foreign import stdout :: forall r. Writable r

main :: Effect Unit
main = do
  testBasic
  testUpgrade
  testHttpsServer
  runAff_ (case _ of
    Left err -> do
      Console.error (message err)
      Process.exit' 1
    Right _ -> pure unit) do
    testHttps
    testCookies

killServer :: forall transmissionType. HttpServer' transmissionType -> Effect Unit
killServer s = do
  let ns = Server.toNetServer s
  closeAllConnections s
  NetServer.close ns

respond :: Effect Unit -> IncomingMessage IMServer -> ServerResponse -> Effect Unit
respond closeServer req res = do
  ServerResponse.setStatusCode 200 res
  let
    inputStream = IM.toReadable req
    om = ServerResponse.toOutgoingMessage res
    outputStream = OM.toWriteable om

  log (IM.method req <> " " <> IM.url req)
  case IM.method req of
    "GET" -> do
      let
        html = foldMap (_ <> "\n")
          [ "<form method='POST' action='/'>"
          , "  <input name='text' type='text'>"
          , "  <input type='submit'>"
          , "</form>"
          ]

      OM.setHeader "Content-Type" "text/html" om
      void $ Stream.writeString outputStream UTF8 html
      Stream.end outputStream
    "POST" ->
      pipe inputStream outputStream
    _ ->
      unsafeCrashWith "Unexpected HTTP method"
  closeServer

testBasic :: Effect Unit
testBasic = do
  server <- HTTP.createServer
  server # once_ Server.requestH (respond (killServer server))
  let netServer = Server.toNetServer server
  netServer # once_ NetServer.listeningH do
    mbAddr <- NetServer.addressTcp netServer
    case mbAddr of
      Nothing -> unsafeCrashWith "testBasic: missing server address"
      Just { port } -> do
        log $ "Listening on port " <> show port <> "."
        let uri = "http://localhost:" <> show port
        log ("GET " <> uri <> ":")
        req <- HTTP.get uri
        req # once_ Client.responseH logResponse
        end (OM.toWriteable $ Client.toOutgoingMessage req)
  listenTcp netServer { host: "localhost", port: 0 }

mockCert :: String
mockCert =
  """-----BEGIN CERTIFICATE-----
MIIDWDCCAkCgAwIBAgIJAKm4yWuzx7UpMA0GCSqGSIb3DQEBCwUAMEExCzAJBgNV
BAYTAlVTMRMwEQYDVQQIDApDYWxpZm9ybmlhMR0wGwYDVQQKDBRwdXJlc2NyaXB0
LW5vZGUtaHR0cDAeFw0xNzA3MjMwMTM4MThaFw0xNzA4MjIwMTM4MThaMEExCzAJ
BgNVBAYTAlVTMRMwEQYDVQQIDApDYWxpZm9ybmlhMR0wGwYDVQQKDBRwdXJlc2Ny
aXB0LW5vZGUtaHR0cDCCASIwDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEBAMrI
7YGwOVZJGemgeGm8e6MTydSQozxlHYwshHDb83pB2LUhkguSRHoUe9CO+uDGemKP
BHMHFCS1Nuhgal3mnCPNbY/57mA8LDIpjJ/j9UD85Aw5c89yEd8MuLoM1T0q/APa
LOmKMgzvfpA0S1/6Hr5Ef/tGdE1gFluVirhgUqvbIBJzqTraQq89jwf+4YmzjCO7
/6FIY0pn4xgcSGyd3i2r/DGbL42QlNmq2MarxxdFJo1llK6YIBhS/fAJCp6hsAnX
+m4hClvJ17Rt+46q4C7KCP6J1U5jFIMtDF7jw6uBr/macenF/ApAHUW0dAiBP9qG
fI2l64syxNSUS3of9p0CAwEAAaNTMFEwHQYDVR0OBBYEFPlsFrLCVM6zgXzKMkDN
lzkLLoCfMB8GA1UdIwQYMBaAFPlsFrLCVM6zgXzKMkDNlzkLLoCfMA8GA1UdEwEB
/wQFMAMBAf8wDQYJKoZIhvcNAQELBQADggEBAKvNsmnuO65CUnU1U85UlXYSpyA2
f1SVCwKsRB9omFCbtJv8nZOrFSfooxdNJ0LiS7t4cs6v1+441+Sg4aLA14qy4ezv
Fmjt/0qfS3GNjJRr9KU9ZdZ3oxu7qf2ILUneSJOuU/OjP42rZUV6ruyauZB79PvB
25ENUhpA9z90REYjHuZzUeI60/aRwqQgCCwu5XYeIIxkD+WBPh2lxCfASwQ6/1Iq
fEkZtgzKvcprF8csbb2RNu2AVF2jdxChtl/FCUlSSX13VCROf6dOYJPid9s/wKpE
nN+b2NNE8OJeuskvEckzDe/hbkVptUNi4q2G8tBoKjPPTjdiLjtxuNz7OT0=
-----END CERTIFICATE-----"""

mockKey :: String
mockKey =
  """-----BEGIN PRIVATE KEY-----
MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDKyO2BsDlWSRnp
oHhpvHujE8nUkKM8ZR2MLIRw2/N6Qdi1IZILkkR6FHvQjvrgxnpijwRzBxQktTbo
YGpd5pwjzW2P+e5gPCwyKYyf4/VA/OQMOXPPchHfDLi6DNU9KvwD2izpijIM736Q
NEtf+h6+RH/7RnRNYBZblYq4YFKr2yASc6k62kKvPY8H/uGJs4wju/+hSGNKZ+MY
HEhsnd4tq/wxmy+NkJTZqtjGq8cXRSaNZZSumCAYUv3wCQqeobAJ1/puIQpbyde0
bfuOquAuygj+idVOYxSDLQxe48Orga/5mnHpxfwKQB1FtHQIgT/ahnyNpeuLMsTU
lEt6H/adAgMBAAECggEBALSe/54SXx/SAPitbFOSBPYefBmPszXqQsVGKbl00IvG
9sVvX2xbHg83C4masS9g2kXLaYUjevevSXb12ghFjjH9mmcxkPe64QrVI2KPYzY9
isqwqczOp8hqxmdBYvYWwV6VCIgEBcyrzamYSsL0QEntLamc+Z6pxYBR1LuhYEGd
Vq0A+YL/4CZi320+pt05u/635Daon33JqhvDa0QK5xvFYKEcB+IY5eqByOx7nJl8
A55oVagBVjpi//rwoge5aCfbcdyHUmBFYkuCI6SJhvwDmfSHWDkyWWsZAJY5sosN
a824N7XX5ZiBYir+E4ldC6ZlFOnQK5f6Fr0MJeM8uikCgYEA+HAgYgKBpezCrJ0B
I/inIfynaW8k3SCSQhYvqPK591cBKXwghCG2vpUwqIVO/ROP070L9/EtNrFs5fPv
xHQA8P3Weeail6gl9UR5oKNU3bcbIFunUtWi1ua86g/aaofub/hBq2xR+HSnV91W
Ycwewyfc/0j94kDOAFgSGOz0BscCgYEA0PUQXtuu05YTmz2TDtknCcQOVm/UnEg6
1FsKPzmoxWsAMtHXf3FbD3vHql1JfPTJPNcxEEL6fhA1l7ntailHltx8dt9bXmYJ
ANM0n8uSKde5MoFbMhmyYTcRxJW9EC2ivqLotd5iL1mbfvdF02cWmr/5KNxUO1Hk
7TkJturwo3sCgYBc/gNxDEUhKX05BU/O+hz9QMgdVAf1aWK1r/5I/AoWBhAeSiMV
slToA4oCGlwVqMPWWtXnCfSFm2YKsQNXgqBzlGA6otTLdZo3s1jfgyOaFhbmRshb
3jGkxRuDdUmpRJZAfSl/k/0exfN5lRTnaHM/U2WKfPTjQqSZRl4HzHIPMwKBgFVE
W0zKClou+Is1oifB9wsmJM+izLiFRPRYviK0raj5k9gpBu3rXMRBt2VOsek6nk+k
ZFIFcuA0Txo99aKHe74U9PkxBcDMlEnw5Z17XYaTj/ALFyKnl8HRzf9RNxg99xYh
tiJYv+ogf7JcxvKQM4osYkkJN5oJPgiLaOpqjo23AoGBAN3g5kvsYj3OKGh89pGk
osLeL+NNUBDvFsrvFzPMwPGDup6AB1qX1pc4RfyQGzDJqUSTpioWI5v1O6Pmoiak
FO0u08Tb/091Bir5kgglUSi7VnFD3v8ffeKpkkJvtYUj7S9yoH9NQPVhKVCq6mna
TbGfXbnVfNmqgQh71+k02p6S
-----END PRIVATE KEY-----"""

testHttpsServer :: Effect Unit
testHttpsServer = do
  mockKey' <- Buffer.fromString mockKey UTF8
  mockCert' <- Buffer.fromString mockCert UTF8
  server <- HTTPS.createSecureServer'
    { key: [ mockKey' ]
    , cert: [ mockCert' ]
    }
  server # once_ Server.requestH (respond (killServer server))
  let netServer = Server.toNetServer server
  netServer # once_ NetServer.listeningH do
    mbAddr <- NetServer.addressTcp netServer
    case mbAddr of
      Nothing -> unsafeCrashWith "testHttpsServer: missing server address"
      Just { port } -> do
        log $ "Listening on port " <> show port <> "."
        let
          optsR =
            { protocol: "https:"
            , method: "GET"
            , hostname: "localhost"
            , port
            , path: "/"
            , rejectUnauthorized: false
            }
        log $ optsR.method <> " " <> optsR.protocol <> "//" <> optsR.hostname <> ":" <> show optsR.port <> optsR.path <> ":"
        req <- HTTPS.requestOpts optsR
        req # once_ Client.responseH logResponse
        end (OM.toWriteable $ Client.toOutgoingMessage req)
  listenTcp netServer { host: "localhost", port: 0 }

testHttps :: Aff Unit
testHttps = testLocalHttps "local HTTPS" "/https?case=tls" Nothing "local HTTPS response\n"

testCookies :: Aff Unit
testCookies = testLocalHttps "local cookies" "/cookies"
  (Just [ "cookie1=firstcookie; Path=/", "cookie2=secondcookie; HttpOnly; Secure" ])
  "local cookies response\n"

-- The fixture wrapper supplies a loopback URL and a trusted test certificate.
-- HTTPS.get keeps its default certificate verification enabled.
testLocalHttps :: String -> String -> Maybe (Array String) -> String -> Aff Unit
testLocalHttps name path expectedCookies expectedBody = do
  configured <- liftEffect $ Process.lookupEnv "GOPURS_TEST_HTTPS_BASE_URL"
  let base = case configured of
        Just value -> value
        Nothing -> unsafeCrashWith "Run these tests through test/https-fixture.mjs"
  makeAff \done -> do
    req <- HTTPS.get (base <> path)
    OM.toWriteable (Client.toOutgoingMessage req) # once_ Stream.errorH (done <<< Left)
    req # once_ Client.responseH \response -> do
      if IM.statusCode response /= 200 then
        done $ Left $ error $ name <> ": unexpected status " <> show (IM.statusCode response)
      else if IM.cookies response /= expectedCookies then
        done $ Left $ error $ name <> ": unexpected Set-Cookie values " <> show (IM.cookies response)
      else do
        body <- Ref.new ""
        let readable = IM.toReadable response
        readable # once_ Stream.errorH (done <<< Left)
        readable # once_ Stream.endH do
          actual <- Ref.read body
          if actual /= expectedBody then
            done $ Left $ error $ name <> ": unexpected body " <> show actual
          else do
            log $ "PASS " <> name
            done $ Right unit
        readable # on_ Stream.dataH \chunk -> do
          text <- Buffer.toString UTF8 chunk
          Ref.modify_ (_ <> text) body
    pure nonCanceler

logResponse :: forall imTy. IncomingMessage imTy -> Effect Unit
logResponse response = void do
  log "Headers:"
  logShow $ IM.headers response
  log "Cookies:"
  logShow $ IM.cookies response
  log "Response:"
  pipe (IM.toReadable response) stdout

testUpgrade :: Effect Unit
testUpgrade = launchAff_ do
  server <- liftEffect HTTP.createServer
  let netServer = Server.toNetServer server
  httpPort <- waitUntilListening netServer

  -- This tests that the upgrade callback is not called when the request is not an HTTP upgrade
  doRegularRequest httpPort server

  -- These two requests test that the upgrade callback is called and that it has
  -- access to the original request and can write to the underlying TCP socket
  checkUpgradeRequest httpPort server
  checkWebSocketUpgrade httpPort server

  liftEffect do
    closeAllConnections server
    NetServer.close netServer
  where
  waitUntilListening netServer = makeAff \done -> do
    netServer # once_ NetServer.listeningH do
      mbAddr <- NetServer.addressTcp netServer
      case mbAddr of
        Nothing -> done $ Left $ error "testUpgrade: missing server address"
        Just { port } -> do
          log $ "Listening on port " <> show port <> "."
          done $ Right port
    listenTcp netServer { host: "localhost", port: 0 }
    pure nonCanceler

  doRegularRequest httpPort server = makeAff \done -> do
    rmListener <- server # once Server.upgradeH \_ _ _ -> do
      unsafeCrashWith "testUpgrade - regularRequest - got an upgrade request when expected simple request"
    server # once_ Server.requestH (respond mempty)

    reqSimple <- HTTP.requestOpts { port: httpPort }
    reqSimple # once_ Client.responseH \response -> do
      if (IM.statusCode response /= 200) then
        unsafeCrashWith $ "testUpgrade - regularRequest - unexpected response to simple request: " <> show (IM.statusCode response)
      else do
        rmListener
        log "testUpgrade - regularRequest - Got regular response."
        done $ Right unit
    end (OM.toWriteable $ Client.toOutgoingMessage reqSimple)
    pure nonCanceler

  checkUpgradeRequest httpPort server = makeAff \done -> do
    rmListener <- server # once Server.requestH \_ -> do
      unsafeCrashWith "testUpgrade - checkUpgradeRequest - request handler fired instead of upgrade handler"
    server # once_ Server.upgradeH \req socket _ -> do
      case fromMaybe "" $ lookup "upgrade" $ IM.headers req of
        "websocket" ->
          unsafeCrashWith "testUpgrade - checkUpgradeRequest - expected non-websocket upgrade but got websocket upgrade"
        _ -> do
          void $ Stream.writeString (Socket.toDuplex socket) UTF8
            "HTTP/1.1 426 Upgrade Required\r\nContent-Length: 0\r\n\r\n"
          void $ Stream.end (Socket.toDuplex socket)

    reqUpgrade <- HTTP.requestOpts
      { port: httpPort
      , headers: unsafeCoerce
          { "Connection": "upgrade"
          , "Upgrade": "something"
          }
      }
    reqUpgrade # once_ Client.responseH \response -> do
      if (IM.statusCode response /= 426) then
        unsafeCrashWith $ "Unexpected response to upgrade request on `testUpgrade`: " <> show (IM.statusCode response)
      else do
        rmListener
        log "testUpgrade - checkUpgradeRequest - Got upgrade required response."
        done $ Right unit
    end (OM.toWriteable $ Client.toOutgoingMessage reqUpgrade)
    pure nonCanceler

  checkWebSocketUpgrade httpPort server = makeAff \done -> do
    rmListener <- server # once Server.requestH \_ -> do
      unsafeCrashWith "testUpgrade - checkWebSocketUpgrade - request handler fired instead of upgrade handler"
    server # once_ Server.upgradeH \req socket _ -> do
      case fromMaybe "" $ lookup "upgrade" $ IM.headers req of
        "websocket" -> do
          void $ Stream.writeString (Socket.toDuplex socket) UTF8
            "HTTP/1.1 101 Switching Protocols\r\nContent-Length: 0\r\n\r\n"
          void $ Stream.end (Socket.toDuplex socket)
        _ ->
          unsafeCrashWith "testUpgrade - checkWebSocketUpgrade - expected websocket upgrade but got non-websocket upgrade"

    reqWSUpgrade <- HTTP.requestOpts
      { port: httpPort
      , headers: unsafeCoerce
          { "Connection": "upgrade"
          , "Upgrade": "websocket"
          }
      }
    reqWSUpgrade # once_ Client.responseH \response -> do
      if (IM.statusCode response /= 101) then
        unsafeCrashWith "Unexpected response to websocket upgrade request on `testUpgrade`"
      else do
        rmListener
        mbSocket <- IM.socket response
        for_ mbSocket \socket -> do
          log "Destroying socket"
          Stream.destroy (Socket.toDuplex socket)
        log "testUpgrade - checkWebSocketUpgrade - Successfully upgraded to websocket."
        done $ Right unit

    end (OM.toWriteable $ Client.toOutgoingMessage reqWSUpgrade)
    pure nonCanceler

