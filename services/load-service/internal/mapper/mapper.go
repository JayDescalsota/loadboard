package mapper

import (
	"load-service/graph/model"
	"load-service/internal/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func InputLoadToParams(input model.InputLoad) db.CreateLoadParams {

	id := uuid.New()

	return db.CreateLoadParams{
		ID: uuid.UUID(id),

		OriginUnit:      input.OriginUnit,
		OriginStreet:    input.OriginStreet,
		OriginBarangay:  input.OriginBarangay,
		OriginCity:      input.OriginCity,
		OriginProvince:  input.OriginProvince,
		OriginZipCode:   input.OriginZIPCode,
		OriginLatitude:  input.OriginLatitude,
		OriginLongitude: input.OriginLongitude,

		DestinationUnit:      input.DestinationUnit,
		DestinationStreet:    input.DestinationStreet,
		DestinationBarangay:  input.DestinationBarangay,
		DestinationCity:      input.DestinationCity,
		DestinationProvince:  input.DestinationProvince,
		DestinationZipCode:   input.DestinationZIPCode,
		DestinationLatitude:  input.DestinationLatitude,
		DestinationLongitude: input.DestinationLongitude,

		Weight:    &input.Weight,
		Dimension: &input.Dimension,
		Price:     &input.Price,

		PickupTime: pgtype.Timestamptz{
			Time:  input.PickupTime,
			Valid: true,
		},

		DeliveryTime: pgtype.Timestamptz{
			Time:  input.DeliveryTime,
			Valid: true,
		},
	}
}

func DBLoadToGraph(load db.Load) *model.Load {
	return &model.Load{
		ID: load.ID.String(),

		OriginUnit:      load.OriginUnit,
		OriginStreet:    load.OriginStreet,
		OriginBarangay:  load.OriginBarangay,
		OriginCity:      load.OriginCity,
		OriginProvince:  load.OriginProvince,
		OriginZIPCode:   load.OriginZipCode,
		OriginLongitude: load.OriginLongitude,
		OriginLatitude:  load.OriginLatitude,

		DestinationUnit:      load.DestinationUnit,
		DestinationStreet:    load.DestinationStreet,
		DestinationBarangay:  load.DestinationBarangay,
		DestinationCity:      load.DestinationCity,
		DestinationProvince:  load.DestinationProvince,
		DestinationZIPCode:   load.DestinationZipCode,
		DestinationLongitude: load.DestinationLongitude,
		DestinationLatitude:  load.DestinationLatitude,

		Weight:    *load.Weight,
		Dimension: *load.Dimension,
		Price:     *load.Price,

		PickupTime:   load.PickupTime.Time,
		DeliveryTime: load.DeliveryTime.Time,
	}
}
