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

func TestJobRepositoryDbInsert(t *testing.T) {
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

	job, err := domain.NewJob("output_path", "Pending", video)
	require.Nil(t, err)

	repoJob := repositories.NewJobRepository(db)
	_, err = repoJob.Insert(job)
	require.NoError(t, err)

	j, err := repoJob.Find(job.ID)

	require.Nil(t, err)
	require.NotEmpty(t, j.ID)
	require.Equal(t, j.ID, job.ID)
	require.Equal(t, j.VideoID, video.ID)

}

func TestJobRepositoryDbUpdate(t *testing.T) {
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

	job, err := domain.NewJob("output_path", "Pending", video)
	require.Nil(t, err)

	repoJob := repositories.NewJobRepository(db)
	_, err = repoJob.Insert(job)

	require.NoError(t, err)

	job.Status = "Complete"

	_, err = repoJob.Update(job)
	require.NoError(t, err)

	j, err := repoJob.Find(job.ID)

	require.Nil(t, err)
	require.NotEmpty(t, j.ID)
	require.Equal(t, j.Status, job.Status)

}
