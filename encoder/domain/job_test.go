package domain_test

import (
	"testing"
	"time"

	"github.com/carloshss0/video_encoder/domain"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/require"
)

func TestNewJob(t *testing.T) {
	video := domain.NewVideo()
	video.ID = uuid.NewV4().String()
	video.FilePath = "path"
	video.CreatedAt = time.Now()

	job, err := domain.NewJob("path", "Converted", video)

	require.NotNil(t, job)
	require.Nil(t, err)
}

func TestNewJobVideoWithoutId(t *testing.T) {
	video := domain.NewVideo()
	video.FilePath = "path"
	video.CreatedAt = time.Now()

	_, err := domain.NewJob("path", "Pending", video)
	require.Error(t, err)
}

func TestNewJobWithoutVideo(t *testing.T) {
	_, err := domain.NewJob("path", "Pending", nil)
	require.Error(t, err)
}
