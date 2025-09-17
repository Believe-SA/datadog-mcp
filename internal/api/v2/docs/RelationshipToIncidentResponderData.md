# RelationshipToIncidentResponderData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | A unique identifier that represents the responder. | 
**Type** | [**IncidentRespondersType**](IncidentRespondersType.md) |  | 

## Methods

### NewRelationshipToIncidentResponderData

`func NewRelationshipToIncidentResponderData(id string, type_ IncidentRespondersType, ) *RelationshipToIncidentResponderData`

NewRelationshipToIncidentResponderData instantiates a new RelationshipToIncidentResponderData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToIncidentResponderDataWithDefaults

`func NewRelationshipToIncidentResponderDataWithDefaults() *RelationshipToIncidentResponderData`

NewRelationshipToIncidentResponderDataWithDefaults instantiates a new RelationshipToIncidentResponderData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToIncidentResponderData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToIncidentResponderData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToIncidentResponderData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RelationshipToIncidentResponderData) GetType() IncidentRespondersType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToIncidentResponderData) GetTypeOk() (*IncidentRespondersType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToIncidentResponderData) SetType(v IncidentRespondersType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


