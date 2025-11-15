package postgresql_test

import (
	"os"
	"testing"
	"time"

	"voice/writer/configuration"
	"voice/writer/internal/api/infrastructure/repository/postgresql"

	sharedModel "github.com/daeroworld/shared/model"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/daeroworld/shared/database"
)

var (
	db   *database.PostgresqlWrapper
	repo postgresql.IFileRepository
)

func setupTestDB() *database.PostgresqlWrapper {
	config := configuration.NewVariable()
	return database.ConnectPostgresqlDatabase(config.Database)
}

func TestMain(m *testing.M) {
	db = setupTestDB()
	repo = postgresql.NewFileRepository(db)
	code := m.Run()
	os.Exit(code)
}

func measure(t *testing.T, name string, fn func()) {
	start := time.Now()
	fn()
	t.Logf("%s took %v", name, time.Since(start))
}

func createTestFile() *sharedModel.File {
	return &sharedModel.File{
		Id:       uuid.New(),
		Filename: "TEST",
		Status:   int(sharedModel.PROCESSING),

		// Add other required fields based on your File model
	}
}

func TestCreateNewFile(t *testing.T) {
	t.Run("WarmUp", func(t *testing.T) {
		measure(t, "WarmUp", func() {
			file := createTestFile()

			result, err := repo.Upsert(file)

			require.NoError(t, err)
			assert.NotNil(t, result)

			var found sharedModel.File
			err = db.Driver.First(&found, "id = ?", file.Id).Error
			require.NoError(t, err)
		})

	})

	t.Run("Save", func(t *testing.T) {
		measure(t, "Sav", func() {
			file := createTestFile()

			result, err := repo.Save(file)

			require.NoError(t, err)
			assert.NotNil(t, result)

			var found sharedModel.File
			err = db.Driver.First(&found, "id = ?", file.Id).Error
			require.NoError(t, err)
		})

	})

	t.Run("Upsert", func(t *testing.T) {
		measure(t, "Ust", func() {
			file := createTestFile()

			result, err := repo.Upsert(file)

			require.NoError(t, err)
			assert.NotNil(t, result)

			var found sharedModel.File
			err = db.Driver.First(&found, "id = ?", file.Id).Error
			require.NoError(t, err)
		})

	})

	t.Run("Create", func(t *testing.T) {
		measure(t, "Crt", func() {
			file := createTestFile()

			result, err := repo.Create(file)

			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, file.Id, result.Id)

			// Verify it's in the database
			var found sharedModel.File
			err = db.Driver.First(&found, "id = ?", file.Id).Error
			require.NoError(t, err)
			assert.Equal(t, file.Id, found.Id)
		})

	})

}

func TestDuplicateFile(t *testing.T) {
	t.Run("WarmUp", func(t *testing.T) {
		measure(t, "WarmUp", func() {
			file := createTestFile()

			result, err := repo.Upsert(file)

			require.NoError(t, err)
			assert.NotNil(t, result)

			var found sharedModel.File
			err = db.Driver.First(&found, "id = ?", file.Id).Error
			require.NoError(t, err)
		})

	})
	t.Run("Create", func(t *testing.T) {
		measure(t, "Crt", func() {
			file := createTestFile()

			_, err := repo.Create(file)
			require.NoError(t, err)
			file.Status = int(sharedModel.COMPLETED)
			_, err = repo.Create(file)
			assert.Error(t, err)
		})

	})

	t.Run("Save", func(t *testing.T) {
		measure(t, "Sav", func() {
			file := createTestFile()

			_, err := repo.Save(file)
			require.NoError(t, err)
			file.Status = int(sharedModel.COMPLETED)
			_, err = repo.Save(file)
			assert.NoError(t, err)
		})

	})

	t.Run("Upsert", func(t *testing.T) {
		measure(t, "Ust", func() {
			file := createTestFile()

			_, err := repo.Upsert(file)
			require.NoError(t, err)
			file.Status = int(sharedModel.COMPLETED)
			_, err = repo.Upsert(file)
			assert.NoError(t, err)
		})

	})

}

func TestCreate(t *testing.T) {

	t.Run("creates new file if not exists", func(t *testing.T) {
		file := createTestFile()

		result, err := repo.Create(file)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, file.Id, result.Id)

		// Verify it's in the database
		var found sharedModel.File
		err = db.Driver.First(&found, "id = ?", file.Id).Error
		require.NoError(t, err)
		assert.Equal(t, file.Id, found.Id)
	})

	t.Run("fails to create duplicate file", func(t *testing.T) {
		file := createTestFile()

		_, err := repo.Create(file)
		require.NoError(t, err)

		_, err = repo.Create(file)
		assert.Error(t, err)
	})
}

func TestSave(t *testing.T) {

	t.Run("creates new file if not exists", func(t *testing.T) {
		file := createTestFile()

		result, err := repo.Save(file)

		require.NoError(t, err)
		assert.NotNil(t, result)

		var found sharedModel.File
		err = db.Driver.First(&found, "id = ?", file.Id).Error
		require.NoError(t, err)
	})

	t.Run("updates existing file", func(t *testing.T) {
		file := createTestFile()
		_, err := repo.Create(file)
		require.NoError(t, err)

		// Modify the file
		file.TotalChunks = 10
		file.Status = int(sharedModel.COMPLETED)

		result, err := repo.Save(file)

		require.NoError(t, err)
		assert.Equal(t, 10, result.TotalChunks)
		assert.Equal(t, int(sharedModel.COMPLETED), result.Status)

		// Verify in database
		var found sharedModel.File
		err = db.Driver.First(&found, "id = ?", file.Id).Error
		require.NoError(t, err)
		assert.Equal(t, 10, found.TotalChunks)
		assert.Equal(t, int(sharedModel.COMPLETED), found.Status)
	})
}

func TestUpsert(t *testing.T) {

	t.Run("creates new file if not exists", func(t *testing.T) {
		file := createTestFile()

		result, err := repo.Upsert(file)

		require.NoError(t, err)
		assert.NotNil(t, result)

		var found sharedModel.File
		err = db.Driver.First(&found, "id = ?", file.Id).Error
		require.NoError(t, err)
	})

	t.Run("updates all fields on conflict", func(t *testing.T) {
		file := createTestFile()
		file.TotalChunks = 5
		_, err := repo.Create(file)
		require.NoError(t, err)

		// Create a new file object with same Id but different values
		updatedFile := &sharedModel.File{
			Id:          file.Id,
			Status:      int(sharedModel.COMPLETED),
			TotalChunks: 20,
		}

		result, err := repo.Upsert(updatedFile)

		require.NoError(t, err)
		assert.Equal(t, int(sharedModel.COMPLETED), result.Status)
		assert.Equal(t, 20, result.TotalChunks)

		// Verify in database
		var found sharedModel.File
		err = db.Driver.First(&found, "id = ?", file.Id).Error
		require.NoError(t, err)
		assert.Equal(t, int(sharedModel.COMPLETED), found.Status)
		assert.Equal(t, 20, found.TotalChunks)
	})
}
