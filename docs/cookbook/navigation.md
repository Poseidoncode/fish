# Navigation

[`examples/cookbook/navigation`](../../examples/cookbook/navigation/main.go)
has two top-level destinations, Projects and Settings, and a detail page
opened from the project list.

## Destinations: Scaffold

`fish.Scaffold` draws the destinations as a bottom bar on phones, a rail
on tablets and a sidebar on desktops, and shows the selected one:

```go
s := fish.Scaffold(u.th, &u.tabs, u.content, u.dests...)
s.Title = "Navigation"
return s.Layout(gtx)
```

`u.tabs.Selected` is the index of the destination.

## Pages: Navigator

A `fish.Navigator` is a stack of routes. A route has a name and an
argument, here the index of the project:

```go
u.nav.Push(routeDetail, i) // open
u.nav.Pop()                // back
```

`fish.NavigatorView` draws the current route with a short transition and
pops the stack on Alt+Left and the Android back button. Give the detail
page an app bar with a back `IconButton` for mouse and touch users.

Each destination with pages of its own keeps its own navigator, so
switching to Settings and back returns to the same project.

## Tests

`main_test.go` opens a project by clicking its row, goes back with the
button and with Alt+Left, and runs the same steps in a phone-sized
window.
