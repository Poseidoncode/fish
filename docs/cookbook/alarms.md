# Alarms

[`examples/cookbook/alarms`](../../examples/cookbook/alarms/main.go)
keeps a few process alarms, lets you raise and clear more, and lets an
operator acknowledge them in a `controls.AlarmList`.

## The program owns the alarms

The list shows a copy. Give it the program's alarms when they change,
and give the program what the operator acknowledged, every frame:

```go
if ids := u.list.Acknowledged(); len(ids) > 0 {
	u.plant.acknowledge(ids)
}
if u.plant.changed {
	u.list.Set(u.plant.alarms)
	u.plant.changed = false
}
```

`Alarm.ID` must stay the same for the life of an alarm; the selection
follows it.

## Clearing

When the condition goes away, mark the alarm inactive. Keep it until it
is acknowledged too, then remove it, so nobody misses an alarm that came
and went. The list sorts by priority, then newest first, and its filter
buttons show all, unacknowledged or active alarms.

## Summing up

An indicator light shows whether anything waits for acknowledgement. Its
label says it in words, for people who can't tell red from green.

## Tests

`main_test.go` checks the program's rules on their own, then clicks an
alarm, acknowledges it from the keyboard and checks that the program got
it.
