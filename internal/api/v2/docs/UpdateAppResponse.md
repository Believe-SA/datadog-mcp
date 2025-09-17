# UpdateAppResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**UpdateAppResponseData**](UpdateAppResponseData.md) |  | [optional] 
**Included** | Pointer to [**[]Deployment**](Deployment.md) | Data on the version of the app that was published. | [optional] 
**Meta** | Pointer to [**AppMeta**](AppMeta.md) |  | [optional] 
**Relationship** | Pointer to [**AppRelationship**](AppRelationship.md) |  | [optional] 

## Methods

### NewUpdateAppResponse

`func NewUpdateAppResponse() *UpdateAppResponse`

NewUpdateAppResponse instantiates a new UpdateAppResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAppResponseWithDefaults

`func NewUpdateAppResponseWithDefaults() *UpdateAppResponse`

NewUpdateAppResponseWithDefaults instantiates a new UpdateAppResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *UpdateAppResponse) GetData() UpdateAppResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UpdateAppResponse) GetDataOk() (*UpdateAppResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UpdateAppResponse) SetData(v UpdateAppResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *UpdateAppResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *UpdateAppResponse) GetIncluded() []Deployment`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *UpdateAppResponse) GetIncludedOk() (*[]Deployment, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *UpdateAppResponse) SetIncluded(v []Deployment)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *UpdateAppResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *UpdateAppResponse) GetMeta() AppMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *UpdateAppResponse) GetMetaOk() (*AppMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *UpdateAppResponse) SetMeta(v AppMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *UpdateAppResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetRelationship

`func (o *UpdateAppResponse) GetRelationship() AppRelationship`

GetRelationship returns the Relationship field if non-nil, zero value otherwise.

### GetRelationshipOk

`func (o *UpdateAppResponse) GetRelationshipOk() (*AppRelationship, bool)`

GetRelationshipOk returns a tuple with the Relationship field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationship

`func (o *UpdateAppResponse) SetRelationship(v AppRelationship)`

SetRelationship sets Relationship field to given value.

### HasRelationship

`func (o *UpdateAppResponse) HasRelationship() bool`

HasRelationship returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


