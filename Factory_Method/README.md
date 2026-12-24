# Фабричный метод (Factory Method)

**Фабричный метод** — порождающий паттерн, который позволяет передать выбор конкретного типа создаваемого объекта другому классу. Например, при планировании доставки нужно получить транспорт и вызвать у него `Deliver()`. Какой транспорт создать, знает фабрика.

## Как это работает в теории

**Продукт** задаёт интерфейс объектов, с которыми работает программа. **Создатель** объявляет фабричный метод, возвращающий продукт через этот интерфейс. Общая операция создателя вызывает фабричный метод и использует результат. **Конкретные создатели** переопределяют метод и решают, какой продукт вернуть.

```mermaid
classDiagram
    class Creator {
        <<abstract>>
        +planDelivery()
        +createTransport() Transport*
    }
    class Transport {
        <<interface>>
        +deliver()
    }
    Creator <|-- RoadLogistics
    Creator <|-- SeaLogistics
    Creator ..> Transport : использует
    Transport <|.. Truck
    Transport <|.. Ship
    RoadLogistics ..> Truck : создаёт
    SeaLogistics ..> Ship : создаёт
```

Сплошная линия с треугольником обозначает наследование, пунктир с треугольником — реализацию интерфейса. Обычная пунктирная стрелка показывает зависимость.

## Как устроен пример на Go

В [Factory_Method.go](Factory_Method.go) общая операция вынесена в функцию `PlanDelivery`. Она получает фабрику через интерфейс `TransportFactory`. Так в Go выбор реализации происходит через параметр функции без наследования классов.

```mermaid
classDiagram
    class TransportFactory {
        <<interface>>
        +CreateTransport() Transport
    }
    class Transport {
        <<interface>>
        +Deliver() string
    }
    TransportFactory <|.. TruckFactory
    TransportFactory <|.. ShipFactory
    TransportFactory ..> Transport : возвращает
    Transport <|.. Truck
    Transport <|.. Ship
    TruckFactory ..> Truck : создаёт
    ShipFactory ..> Ship : создаёт
```

На диаграмме показаны типы. Связь между двумя интерфейсами проще всего увидеть в самой функции.

```go
func PlanDelivery(factory TransportFactory) {
    transport := factory.CreateTransport()
    fmt.Println(transport.Deliver())
}
```

Проследим, что происходит при выборе морской доставки.

1. Пользователь выбирает пункт `2` в меню доставки. Функция `Run()` вызывает `PlanDelivery(&ShipFactory{})`.
2. Вызов `factory.CreateTransport()` выполняет метод фабрики `ShipFactory` и возвращает `&Ship{}` через интерфейс `Transport`.
3. Вызов `transport.Deliver()` выполняет метод корабля. На экран выводится `Delivering by ship`.

При выборе пункта `1` фабрика `TruckFactory` создаёт грузовик, и та же функция выводит `Delivering by truck`.

## Зачем выделять фабрику

Если добавить авиадоставку, потребуется реализовать `Deliver()` для самолёта, создать фабрику с методом `CreateTransport()` и подключить её в меню. Функция `PlanDelivery` останется прежней. Такой подход особенно полезен, когда у каждого вида транспорта свои правила создания, а порядок дальнейшей работы общий.
