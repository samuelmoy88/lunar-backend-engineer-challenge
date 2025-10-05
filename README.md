# Rockets challenge solution

To solve this challenge I decided to go for an in-memory storage, knowing that it would be easier and faster to set up than a database.

I defined the storage in `internal/storage/store.go` and it's defined as follows:
```go
type Store struct {
	rockets   map[string]*domain.Rocket
	handlers  map[string]domain.EventHandler
	eventChan chan domain.Event
	mu        sync.RWMutex
	logger    *slog.Logger
}
```
a Rocket is a representation of the rocket's current state and it's laid out like this:
```go
type Rocket struct {
	ID              string
	Type            string
	Speed           int
	Mission         string
	Exploded        bool
	ExplosionReason string
	ProcessedMsgs   map[int]bool
	missionMsgNum   int
	mu              sync.RWMutex
}
```
The high level architecture is that we'll receive the messages in the `POST /messages` endpoint, convert them into an Event struct
```go
type Event struct {
	Channel       string
	MessageNumber int
	MessageType   string
	MessageTime   string
	Payload       json.RawMessage
}
```
and then send them over to the Store's event channel. The events are processed asynchronously using a worker pool pattern with 10 goroutines consuming from the channel.
The event handlers must implement the EventHandler interface:
```go
type EventHandler interface {
	EventType() string
	Handle(rocket *Rocket, payload json.RawMessage, msgNum int) error
}
```
All of the different event handlers can be found in the `internal/domain/handlers` folder.

## How to run it
Start the server:
```bash
make run
```
Run the test program (from the rockets executable directory):
```bash
./darwin_arm64/rockets launch "http://localhost:8088/messages" --message-delay=500ms --concurrency-level=1
```
Query the API:
```bash
# Get all rockets (sorted by speed, descending)
curl http://localhost:8088/rockets

# Get a specific rocket
curl http://localhost:8088/rockets/{channel-id}
```
Run tests:
```bash
make test
```
## Design Decisions
### In-Memory Storage
I chose an in-memory approach over a database for a few reasons:

- Velocity: Faster to implement and iterate on during development
- Performance: All data is in memory, no database round trips
- Simplicity: No need to manage database connections, migrations, or schemas
- Scale: For the expected load (dozens to hundreds of rockets), this is perfectly adequate

**Trade-off:** Data is lost if the service restarts. For production, I'd add persistence (PostgreSQL for structured queries, or event sourcing with something like EventStore).
### Worker Pool Pattern
The system uses 10 worker goroutines that consume events from a buffered channel (capacity: 1000).
#### Why async processing?

- The HTTP handler responds immediately (202 Accepted)
- Workers process events in parallel
- Better throughput under high concurrency

**Trade-off:** The client doesn't know if processing succeeded.

### Handling Out-of-Order Messages
Messages can arrive out of order, and some operations are order-sensitive while others aren't.

**Speed Changes:** Order-Insensitive 
Speed changes are deltas (+100, -50), so no matter what order they arrive, the final speed is correct. This is why I apply speed changes immediately without checking message numbers.

**Mission Changes:** Order-Sensitive
Mission changes are absolute values, so to handle this, I track missionMsgNum and only apply mission changes if the message number is higher than what we've seen before:
```go
func (r *Rocket) ChangeMission(newMission string, msgNum int) {
    if msgNum > r.missionMsgNum {
        r.Mission = newMission
        r.missionMsgNum = msgNum
    }
}
```
**Launch:** these messages initialize the rocket. I use r.Speed += speed instead of r.Speed = speed to handle the edge case where speed deltas arrive before the launch message.

Example:
- Message #3 arrives first: SpeedIncrease(+100) → Speed: 0 + 100 = 100
- Message #1 arrives second: Launch(speed: 500) → Speed: 100 + 500 = 600

This works because deltas are commutative. The deduplication map `ProcessedMsgs()` ensures we never process the same message twice, so we won't double-count the launch speed.

**Explosions:** Idempotent, once a rocket explodes, it stays exploded. I check the Exploded flag before applying:
```go
if !r.Exploded {
    r.Exploded = true
    r.ExplosionReason = reason
}
```

### Deduplication
The `ProcessedMsgs` map tracks which message numbers we've seen for each rocket. This handles the "at-least-once" delivery guarantee - if we receive the same message twice, we ignore it.
Trade-off: The map grows unbounded. For production, I'd:

- Use a more memory-efficient data structure (bit set or bloom filter)
- Implement retention policies (delete old message numbers after a time window)
- Or rely on external deduplication (Kafka's exactly-once semantics)

### Concurrency Safety
I took a two level locking strategy:

`Store` mutex: Protects the rockets map when adding/removing rockets

`Rocket` mutex: Protects individual rocket state during updates

This allows different rockets to be updated concurrently while preventing race conditions.

### Sorting
The `GET /rockets` endpoint returns rockets sorted by speed (descending) - showing the fastest rockets first. This seemed like the most useful default for a dashboard.

## What I'd Do Differently for Production
1. **Event Sourcing**
Instead of storing current state, store all events and rebuild state by replaying them. This gives us:

- Perfect audit trail
- Ability to query any moment in time ("what was the state at 3pm?")
- Easy debugging (replay events to reproduce issues)
- Correct ordering (sort events by message number before replay)

	**Trade-off:** More complex, requires caching for performance.

2. **Message Queue (Kafka/RabbitMQ)**

- HTTP endpoint publishes to Kafka
- Workers consume from Kafka partitions
- Kafka handles durability, replay, and ordering
- Partition by channel for per-rocket ordering guarantees

3. **Observability**

- Structured logging (already using slog)
- Metrics (Prometheus): message throughput, processing latency, queue depth
- Tracing (OpenTelemetry): trace a message throughout their lifecycle
- Dashboards (Grafana)

4. **Persistence**

- A database for rocket state
- Event store for event history
- Redis for caching hot data