## Inspired by https://github.com/theotrama/vpn

```go
type IPv4 struct{
  Version         (4 бита)  — версия IP (4 для IPv4)
  IHL             (4 бита)  — длина заголовка в словах по 32 бита
  DSCP + ECN      (8 бит)   — приоритет и управление перегрузкой
  TotalLength     (16 бит)  — размер пакета целиком
  Identification  (16 бит)  — ID для фрагментов
  Flags           (3 бита)  — флаги (DF, MF, резерв)
  FragmentOffset  (13 бит)  — смещение фрагмента
  TimeToLive      (8 бит)   — TTL, сколько маршрутизаторов может пройти
  Protocol        (8 бит)   — тип протокола (6=TCP, 17=UDP, и т.д.)
  HeaderChecksum  (16 бит)  — контрольная сумма заголовка
  SrcAddr         (32 бита) — IP отправителя
  DestAddr        (32 бита) — IP получателя
}
```

type UDP struct {
  SrcPort  — порт отправителя
  DestPort — порт получателя
  Length   — размер UDP + данные
  Checksum — контрольная сумма
}

