# ListAppsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]ListAppsResponseDataItems**](ListAppsResponseDataItems.md) | An array of app definitions. | [optional] 
**Included** | Pointer to [**[]Deployment**](Deployment.md) | Data on the version of the app that was published. | [optional] 
**Meta** | Pointer to [**ListAppsResponseMeta**](ListAppsResponseMeta.md) |  | [optional] 

## Methods

### NewListAppsResponse

`func NewListAppsResponse() *ListAppsResponse`

NewListAppsResponse instantiates a new ListAppsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAppsResponseWithDefaults

`func NewListAppsResponseWithDefaults() *ListAppsResponse`

NewListAppsResponseWithDefaults instantiates a new ListAppsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAppsResponse) GetData() []ListAppsResponseDataItems`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAppsResponse) GetDataOk() (*[]ListAppsResponseDataItems, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAppsResponse) SetData(v []ListAppsResponseDataItems)`

SetData sets Data field to given value.

### HasData

`func (o *ListAppsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *ListAppsResponse) GetIncluded() []Deployment`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ListAppsResponse) GetIncludedOk() (*[]Deployment, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ListAppsResponse) SetIncluded(v []Deployment)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ListAppsResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *ListAppsResponse) GetMeta() ListAppsResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListAppsResponse) GetMetaOk() (*ListAppsResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListAppsResponse) SetMeta(v ListAppsResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListAppsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


