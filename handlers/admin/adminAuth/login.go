package adminAuthentication

import (
	"context"
	"os"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	"security_provider_backend/entity"
	getStreamChatHandler "security_provider_backend/utils/getStream"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Login admin
// @Description Login admin **this api has been tested**
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.LoginAdminReqDto true "login admin"
// @Produce json
// @Success 200 {object} adminAuth.LoginAdminResDto
// @Router /admin/login [post]
func LoginAdmin(c *fiber.Ctx) error {

	var (
		adminColl = database.GetCollection("admin")
		data      adminAuth.LoginAdminReqDto
		admin     entity.AdminEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = adminColl.FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Internal server error, while getting the admin: " + err.Error(),
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	if admin.GetStreamInfo.StreamId == "" && admin.GetStreamInfo.StreamToken == "" {
		getStreamId, getStreamToken, err := getStreamChatHandler.CreateGetStreamUser(admin.Id, admin.FirstName+" "+admin.LastName, admin.Image, admin.GetStreamInfo.StreamId, admin.GetStreamInfo.StreamToken, "admin")
		if err != nil {
			return c.Status(500).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Failed to create GetStream admin: " + err.Error(),
			})
		}

		updateData := bson.M{
			"$set": bson.M{
				"getStreamInfo.streamId":    getStreamId,
				"getStreamInfo.streamToken": getStreamToken,
			},
		}

		_, err = adminColl.UpdateOne(ctx, filter, updateData)
		if err != nil {
			return c.Status(500).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Failed to update admin data: " + err.Error(),
			})
		}
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"Id":    admin.Id,
		"email": smallEmail,
		"role":  "admin",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.LoginAdminResDto{
		Status:  true,
		Message: "Successfully logged in.",
		Customer: &adminAuth.AdminResDto{
			Id:        admin.Id,
			FirstName: admin.FirstName,
			LastName:  admin.LastName,
			Email:     smallEmail,
			Image:     admin.Image,
			CreatedAt: admin.CreatedAt,
			UpdatedAt: admin.UpdatedAt,
			GetStreamInfo: adminAuth.GetStreamInfo{
				StreamToken: admin.GetStreamInfo.StreamToken,
				StreamId:    admin.GetStreamInfo.StreamId,
			},
		},
		Token: _token,
	})
}
