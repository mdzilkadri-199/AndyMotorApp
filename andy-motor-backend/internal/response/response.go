package response

import (
	"net/http"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/pagination"
	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Meta    interface{} `json:"meta,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func OK(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Success(c *gin.Context, message string, data interface{}) {
	OK(c, message, data)
}

func Created(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Paginated(c *gin.Context, message string, data interface{}, meta interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// SuccessWithPagination dipertahankan untuk kompatibilitas pemanggil lama.
// Sebaiknya nanti pemanggil dipindah ke Paginated lalu fungsi ini dihapus.
func SuccessWithPagination(c *gin.Context, message string, data interface{}, total int64, page, limit int) {
	Paginated(c, message, data, pagination.NewMeta(pagination.Params{Page: page, Limit: limit}, total))
}

func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Success: false,
		Message: message,
		Data:    nil,
	})
}

// Error mengirim response error standar. Status HTTP diambil dari apperror.Kind,
// dan error non-apperror otomatis menjadi 500 dengan pesan generik
// sehingga detail internal tidak bocor ke client.
func Error(c *gin.Context, err error) {
	appErr := apperror.From(err)

	resp := Response{
		Success: false,
		Message: appErr.Message,
		Data:    nil,
	}
	if len(appErr.Details) > 0 {
		resp.Errors = appErr.Details
	}

	c.JSON(appErr.HTTPStatus(), resp)
}
