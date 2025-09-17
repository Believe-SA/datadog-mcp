# ContainersResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]ContainerItem**](ContainerItem.md) | Array of Container objects. | [optional] 
**Links** | Pointer to [**ContainersResponseLinks**](ContainersResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**ContainerMeta**](ContainerMeta.md) |  | [optional] 

## Methods

### NewContainersResponse

`func NewContainersResponse() *ContainersResponse`

NewContainersResponse instantiates a new ContainersResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainersResponseWithDefaults

`func NewContainersResponseWithDefaults() *ContainersResponse`

NewContainersResponseWithDefaults instantiates a new ContainersResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ContainersResponse) GetData() []ContainerItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ContainersResponse) GetDataOk() (*[]ContainerItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ContainersResponse) SetData(v []ContainerItem)`

SetData sets Data field to given value.

### HasData

`func (o *ContainersResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *ContainersResponse) GetLinks() ContainersResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ContainersResponse) GetLinksOk() (*ContainersResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ContainersResponse) SetLinks(v ContainersResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ContainersResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ContainersResponse) GetMeta() ContainerMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ContainersResponse) GetMetaOk() (*ContainerMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ContainersResponse) SetMeta(v ContainerMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ContainersResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


