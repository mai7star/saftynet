# SaftyNet

```
func DoSomething() (err error) {
    defer saftynet.Rescue(&err)

    ...
    panic("Ta-da!") // catched by saftynet.Rescue and converted to PanicError.
    ...
}

err := DoSomething()         // err -> PanicError (includeing "Ta-da!")
fmt.Println(err.Error())     // panic: Ta-da!

fmt.Println(err)             // message with traces
```
