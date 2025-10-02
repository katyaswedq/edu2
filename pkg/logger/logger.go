package logger

import "log"

func Info(v ...interface{}) {
    log.Println(append([]interface{}{"INFO:"}, v...)...)
}

func Error(v ...interface{}) {
    log.Println(append([]interface{}{"ERROR:"}, v...)...)
}

func Infof(format string, v ...interface{}) {
    log.Printf("INFO: "+format, v...)
}

func Errorf(format string, v ...interface{}) {
    log.Printf("ERROR: "+format, v...)
}