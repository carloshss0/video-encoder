package domain

import (
	"fmt"
	"time"

	"github.com/asaskevich/govalidator"

	uuid "github.com/google/uuid"
)

const (
	JobStatusPending  = "Pending"
	JobStatusComplete = "Complete"
)

type Job struct {
	ID               string    `json:"job_id" valid:"uuid" gorm:"type:uuid;primary_key"`
	OutputBucketPath string    `json:"output_bucket_path" valid:"notnull"`
	Status           string    `json:"status" valid:"notnull"`
	Video            *Video    `json:"video" valid:"-"`
	VideoID          string    `json:"-" valid:"-" gorm:"column:video_id;type:uuid;notnull"`
	Error            string    `valid:"-"`
	CreatedAt        time.Time `json:"created_at" valid:"-"`
	UpdatedAt        time.Time `json:"updated_at" valid:"-"`
}

func NewJob(output string, video *Video) (*Job, error) {
	if video == nil {
		return nil, fmt.Errorf("video is required")
	}

	if video.ID == "" {
		return nil, fmt.Errorf("video must have an id")
	}

	job := Job{
		OutputBucketPath: output,
		Video:            video,
	}

	job.prepare()

	err := job.Validate()

	if err != nil {
		return nil, err
	}

	return &job, nil

}

func (job *Job) prepare() {

	job.ID = uuid.New().String()
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	job.VideoID = job.Video.ID
	job.Status = JobStatusPending
}

func (job *Job) Validate() error {
	_, err := govalidator.ValidateStruct(job)

	if err != nil {
		return err
	}

	return nil
}
