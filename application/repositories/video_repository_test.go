package repositories_test

import (
	"testing"
	"time"

	"github.com/carloshss0/video_encoder/application/repositories"
	"github.com/carloshss0/video_encoder/domain"
	"github.com/carloshss0/video_encoder/framework/database"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/require"
)

func TestVideoRepostioryDbInsert(t *testing.T) {
	db, err := database.NewDbTest()
	require.NoError(t, err)
	defer db.Close()

	video := domain.NewVideo()
	video.ID = uuid.NewV4().String()
	video.FilePath = "path"
	video.CreatedAt = time.Now()

	repo := repositories.NewVideoRepository(db)
	_, err = repo.Insert(video)
	require.NoError(t, err)

	v, err := repo.Find(video.ID)

	require.NotEmpty(t, v.ID)
	require.Nil(t, err)
	require.Equal(t, v.ID, video.ID)

}
