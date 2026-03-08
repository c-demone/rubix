package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/credentials"
)

const = (
	defaultPort = 9147 // rubix on phone keypad
	version = "0.1.0-poc"
)