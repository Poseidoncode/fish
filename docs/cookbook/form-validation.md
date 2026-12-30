# Form validation

[`examples/cookbook/form-validation`](../../examples/cookbook/form-validation/main.go)
is a sign-up form with a name, an email address, an optional team name
and a terms check box.

## Rules

A `fish.Field` is a text field with rules. Each rule is a
`func(string) string` that returns a message, or `""` when the value is
fine. The first message wins, so put `Required` first.

```go
u.name.Rules = []fish.Rule{th.Required(), th.MinLength(2)}
u.email.Rules = []fish.Rule{th.Required(), th.EmailRule()}
u.team.Rules = []fish.Rule{fish.Pattern(teamRE, "Use lowercase letters, digits and dashes.")}
u.form = fish.Form{Fields: []*fish.Field{&u.name, &u.email, &u.team}}
```

The messages of `Required`, `MinLength` and `EmailRule` come from the
theme's `Strings`, so they follow the language of the window. Your own
rules can be any function.

## When errors show

A field shows its error once the user leaves it, then updates it while
they type, so nobody is scolded for an address they have not finished.
`Form.Validate` shows every error at once and moves the focus to the
first wrong field, which also helps screen reader users:

```go
if u.submit.Clicked(gtx) {
	// Validate shows every error and focuses the first wrong field.
	ok := u.form.Validate(gtx)
	// When ok, use u.name.Editor.Text() …
}
```

Something that is not a text field, like the terms check box, gets its
own message under it the same way.

## After sending

Push a toast to confirm, and `Reset` each field, which clears the text
and hides errors until the next time it is left.

## Tests

`main_test.go` submits an empty form and checks that nothing is sent and
the name field has the focus, then fixes the fields one by one.
