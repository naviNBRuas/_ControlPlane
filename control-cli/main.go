package main

import "controlplane/control-cli/cmd"
import "net/http"
import "os"

func main() {
    root := cmd.NewRootCmd(http.DefaultClient)
    if err := root.Execute(); err != nil {
        os.Exit(1)
    }
}
