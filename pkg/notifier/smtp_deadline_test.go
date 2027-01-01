package notifier

import (
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gomail "gopkg.in/mail.v2"
)

func TestSMTP_ServerThatNeverGreets(t *testing.T) {
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = silent.Close() }()

	dialer := gomail.NewDialer("127.0.0.1", silent.Addr().(*net.TCPAddr).Port, "", "")
	dialer.Timeout = 100 * time.Millisecond
	result := make(chan error, 1)
	go func() {
		_, err := dialer.Dial()
		result <- err
	}()
	select {
	case err := <-result:
		assert.ErrorIs(t, err, os.ErrDeadlineExceeded)
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting for the greeting")
	}
}
