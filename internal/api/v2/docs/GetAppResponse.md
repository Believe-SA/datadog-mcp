# GetAppResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**GetAppResponseData**](GetAppResponseData.md) |  | [optional] 
**Included** | Pointer to [**[]Deployment**](Deployment.md) | Data on the version of the app that was published. | [optional] 
**Meta** | Pointer to [**AppMeta**](AppMeta.md) |  | [optional] 
**Relationship** | Pointer to [**AppRelationship**](AppRelationship.md) |  | [optional] 

## Methods

### NewGetAppResponse

`func NewGetAppResponse() *GetAppResponse`

NewGetAppResponse instantiates a new GetAppResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAppResponseWithDefaults

`func NewGetAppResponseWithDefaults() *GetAppResponse`

NewGetAppResponseWithDefaults instantiates a new GetAppResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GetAppResponse) GetData() GetAppResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetAppResponse) GetDataOk() (*GetAppResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetAppResponse) SetData(v GetAppResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *GetAppResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *GetAppResponse) GetIncluded() []Deployment`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *GetAppResponse) GetIncludedOk() (*[]Deployment, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *GetAppResponse) SetIncluded(v []Deployment)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *GetAppResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *GetAppResponse) GetMeta() AppMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetAppResponse) GetMetaOk() (*AppMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetAppResponse) SetMeta(v AppMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *GetAppResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetRelationship

`func (o *GetAppResponse) GetRelationship() AppRelationship`

GetRelationship returns the Relationship field if non-nil, zero value otherwise.

### GetRelationshipOk

`func (o *GetAppResponse) GetRelationshipOk() (*AppRelationship, bool)`

GetRelationshipOk returns a tuple with the Relationship field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationship

`func (o *GetAppResponse) SetRelationship(v AppRelationship)`

SetRelationship sets Relationship field to given value.

### HasRelationship

`func (o *GetAppResponse) HasRelationship() bool`

HasRelationship returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


