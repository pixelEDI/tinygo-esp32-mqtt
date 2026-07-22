# TinyGo ESP32 MQTT

Ein kleines Beispielprojekt für den ESP32 mit [TinyGo](https://tinygo.org/), WLAN und MQTT.
Die MQTT-Nachrichten werden abonniert und können direkt einen GPIO-Pin schalten.

## Der Start: Wireless mit TinyGo

Seit der Veröffentlichung von [TinyGo 0.41 im April 2026](https://tinygo.org/blog/2026/tinygo-0-41-the-big-release/)
ist Wireless-Unterstützung für ESP32-C3 und ESP32-S3 verfügbar. Damit ist der
Weg frei für echte IoT-Anwendungen mit Go direkt auf dem Mikrocontroller. Dieses
Projekt ist ein erster praktischer Einstieg: TinyGo verbindet sich per WLAN mit
einem MQTT-Broker und reagiert auf Nachrichten.

## Aktuelles Video von mir

▶️ [Aktuelles TinyGo-Video ansehen](https://www.youtube.com/watch?v=n4SNhgLDYBg)

## Beispiele

### `mqtt_relais`

Verbindet sich mit dem WLAN und dem MQTT-Broker. Eine Nachricht auf dem Topic
`tinygo` schaltet den Ausgang `D1`:

- Payload `1` → `D1` wird HIGH
- jede andere Payload → `D1` wird LOW

### `mqtt_subscribe`

Funktioniert wie das Relais-Beispiel, zeigt Statusmeldungen zusätzlich auf einem
SSD1306-OLED-Display (128 × 64 über I²C) an und verwendet den Ausgang `D10`.

## Voraussetzungen

- ESP32-Board mit TinyGo-Unterstützung
- installierte [TinyGo](https://tinygo.org/getting-started/install/)-Toolchain
- WLAN
- MQTT-Broker, standardmäßig `broker.hivemq.com:1883`

## Konfiguration

Vor dem Flashen die Datei `secrets.go` im jeweiligen Beispiel anpassen:

```go
var (
	ssid       = "DEINE_WIFI_SSID"
	password   = "DEIN_WIFI_PASSWORT"
	mqttBroker = "dein-broker:1883"
)
```

`secrets.go` wird durch `.gitignore` nicht eingecheckt. So bleiben deine WLAN-
Zugangsdaten lokal und können nicht versehentlich veröffentlicht werden.

Das MQTT-Topic ist in beiden Beispielen auf `tinygo` festgelegt.

## Flashen und Ausführen

Im jeweiligen Beispielverzeichnis ausführen. Das konkrete `-target` hängt vom
verwendeten ESP32-Board ab:

```bash
cd mqtt_relais
tinygo flash -target <dein-tinygo-target> .
```

Für die Display-Variante:

```bash
cd mqtt_subscribe
tinygo flash -target <dein-tinygo-target> .
```

Zum Testen kann beispielsweise mit einem MQTT-Client auf das Topic `tinygo`
mit Payload `1` oder `0` publiziert werden:

```bash
mosquitto_pub -h broker.hivemq.com -p 1883 -t tinygo -m 1
mosquitto_pub -h broker.hivemq.com -p 1883 -t tinygo -m 0
```

> Der öffentliche Broker eignet sich nur für Tests. Für eigene Projekte besser
> einen privaten Broker und eine authentifizierte Verbindung verwenden.

## Weitere Links

- [TinyGo Xiao Examples](https://github.com/tinygo-org/tinygo-xiao-examples/)
- [Älteres TinyGo-Video](https://www.youtube.com/watch?v=7mOG_d9QSm8)

