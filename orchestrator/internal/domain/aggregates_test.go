package domain

import (
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAggregatesCarryNoORMOrSerializationTags(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeOf(NormalizedJob{}), reflect.TypeOf(Offer{}),
		reflect.TypeOf(Company{}), reflect.TypeOf(Contact{}),
		reflect.TypeOf(Draft{}), reflect.TypeOf(Outreach{}),
		reflect.TypeOf(DeveloperProfile{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			assert.Empty(t, field.Tag.Get("gorm"), "%s.%s carries a gorm tag", typ.Name(), field.Name)
			assert.Empty(t, string(field.Tag), "%s.%s carries a struct tag; domain models stay pure", typ.Name(), field.Name)
		}
	}
}

func TestDeveloperProfileReservesTheDiscretionFields(t *testing.T) {
	profile := DeveloperProfile{Employed: true, CurrentEmployer: "Acme SL", ExcludedCompanies: []string{"Acme SL"}}
	require.True(t, profile.Employed, "discretion-relevant fields are not reserved on the aggregate")
	require.Equal(t, "Acme SL", profile.CurrentEmployer)
	require.Len(t, profile.ExcludedCompanies, 1)
	var _ time.Time // timestamps are pure stdlib; the aggregates use them and nothing else
}
