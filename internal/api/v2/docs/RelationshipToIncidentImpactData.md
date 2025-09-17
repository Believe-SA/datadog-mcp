# RelationshipToIncidentImpactData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | A unique identifier that represents the impact. | 
**Type** | [**IncidentImpactsType**](IncidentImpactsType.md) |  | 

## Methods

### NewRelationshipToIncidentImpactData

`func NewRelationshipToIncidentImpactData(id string, type_ IncidentImpactsType, ) *RelationshipToIncidentImpactData`

NewRelationshipToIncidentImpactData instantiates a new RelationshipToIncidentImpactData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToIncidentImpactDataWithDefaults

`func NewRelationshipToIncidentImpactDataWithDefaults() *RelationshipToIncidentImpactData`

NewRelationshipToIncidentImpactDataWithDefaults instantiates a new RelationshipToIncidentImpactData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToIncidentImpactData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToIncidentImpactData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToIncidentImpactData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RelationshipToIncidentImpactData) GetType() IncidentImpactsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToIncidentImpactData) GetTypeOk() (*IncidentImpactsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToIncidentImpactData) SetType(v IncidentImpactsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


