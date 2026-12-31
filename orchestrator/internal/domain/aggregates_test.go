package domain

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAggregatesCarryNoORMOrSerializationTags(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeOf(NormalizedJob{}), reflect.TypeOf(Offer{}),
		reflect.TypeOf(Company{}), reflect.TypeOf(Contact{}),
		reflect.TypeOf(Draft{}), reflect.TypeOf(ResearchRun{}),
		reflect.TypeOf(WorkerState{}), reflect.TypeOf(ProfileCVRef{}),
		reflect.TypeOf(ActionProposal{}),
		reflect.TypeOf(DeveloperProfile{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			assert.Empty(t, string(field.Tag), "%s.%s carries a struct tag; domain models stay pure", typ.Name(), field.Name)
		}
	}
}
