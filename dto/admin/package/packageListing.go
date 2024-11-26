package packageDto

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetPackagePaginationRes struct {
	Status  bool                      `json:"status"`
	Message string                    `json:"message"`
	Data    PackagePaginationResponse `json:"data"`
}

type PackagePaginationResponse struct {
	Total       int          `json:"total"`
	PerPage     int          `json:"perPage"`
	CurrentPage int          `json:"currentPage"`
	TotalPages  int          `json:"totalPages"`
	PackageRes  []PackageRes `json:"packageRes"`
}

type PackageRes struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	Name           string             `json:"name" bson:"name"`
	GuardsAllotted int64              `json:"guardsAllotted" bson:"guardsAllotted"`
	TimeAllotted   int64              `json:"timeAllotted" bson:"timeAllotted"`
	IsDeleted      bool               `json:"isDeleted" bson:"isDeleted"`
	ArmedType      ArmedType          `json:"armedType" bson:"armedType"`
	UnarmedType    UnarmedType        `json:"unarmedType" bson:"unarmedType"`
}
