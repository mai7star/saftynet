# SafetyNet

```
func DoSomething() (err error) {
    defer safetynet.Rescue(&err)

    ...
    panic("Ta-da!") // catched by safetynet.Rescue and converted to PanicError.
    ...
}

err := DoSomething()         // err -> PanicError (includeing "Ta-da!")
fmt.Println(err.Error())     // panic: Ta-da!

fmt.Println(err)             // message with traces
```
