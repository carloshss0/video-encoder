package domain_test

import (
	"testing"

	"github.com/carloshss0/video_encoder/domain"
	"github.com/stretchr/testify/require"

	uuid "github.com/google/uuid"
)

func TestValidateIfVideoIsEmpty(t *testing.T) {

	video := domain.NewVideo()
	err := video.Validate()

	require.Error(t, err)
}

func TestValidateIfVideoIDIsNotUUID(t *testing.T) {
	video := domain.NewVideo()
	video.ID = "123"
	err := video.Validate()

	require.Error(t, err)
}

func TestValidateWhenAllFieldsAreValid(t *testing.T) {
	video := domain.NewVideo()
	video.ID = uuid.New().String()
	video.ResourceID = uuid.New().String()
	video.FilePath = "test.mp4"
	err := video.Validate()
	require.NoError(t, err)
}
