
package main

import (
	"encoding/gob"
	"flag"
	"fmt"
	"os"
	"path"
	"reflect"

	"github.com/golang/mock/mockgen/model"

	pkg_ "projects.blender.org/studio/flamenco/internal/manager/api_impl"
)

var output = flag.String("output", "", "The output file name, or empty to use stdout.")

func main() {
	flag.Parse()

	its := []struct{
		sym string
		typ reflect.Type
	}{
		
		{ "PersistenceService", reflect.TypeOf((*pkg_.PersistenceService)(nil)).Elem()},
		
		{ "ChangeBroadcaster", reflect.TypeOf((*pkg_.ChangeBroadcaster)(nil)).Elem()},
		
		{ "JobCompiler", reflect.TypeOf((*pkg_.JobCompiler)(nil)).Elem()},
		
		{ "LogStorage", reflect.TypeOf((*pkg_.LogStorage)(nil)).Elem()},
		
		{ "ConfigService", reflect.TypeOf((*pkg_.ConfigService)(nil)).Elem()},
		
		{ "TaskStateMachine", reflect.TypeOf((*pkg_.TaskStateMachine)(nil)).Elem()},
		
		{ "Shaman", reflect.TypeOf((*pkg_.Shaman)(nil)).Elem()},
		
		{ "LastRendered", reflect.TypeOf((*pkg_.LastRendered)(nil)).Elem()},
		
		{ "LocalStorage", reflect.TypeOf((*pkg_.LocalStorage)(nil)).Elem()},
		
		{ "WorkerSleepScheduler", reflect.TypeOf((*pkg_.WorkerSleepScheduler)(nil)).Elem()},
		
		{ "JobDeleter", reflect.TypeOf((*pkg_.JobDeleter)(nil)).Elem()},
		
		{ "FarmStatusService", reflect.TypeOf((*pkg_.FarmStatusService)(nil)).Elem()},
		
	}
	pkg := &model.Package{
		// NOTE: This behaves contrary to documented behaviour if the
		// package name is not the final component of the import path.
		// The reflect package doesn't expose the package name, though.
		Name: path.Base("projects.blender.org/studio/flamenco/internal/manager/api_impl"),
	}

	for _, it := range its {
		intf, err := model.InterfaceFromInterfaceType(it.typ)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Reflection: %v\n", err)
			os.Exit(1)
		}
		intf.Name = it.sym
		pkg.Interfaces = append(pkg.Interfaces, intf)
	}

	outfile := os.Stdout
	if len(*output) != 0 {
		var err error
		outfile, err = os.Create(*output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to open output file %q", *output)
		}
		defer func() {
			if err := outfile.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "failed to close output file %q", *output)
				os.Exit(1)
			}
		}()
	}

	if err := gob.NewEncoder(outfile).Encode(pkg); err != nil {
		fmt.Fprintf(os.Stderr, "gob encode: %v\n", err)
		os.Exit(1)
	}
}
