# ListVulnerableAssetsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]Asset**](Asset.md) | List of vulnerable assets. | 
**Links** | Pointer to [**Links**](Links.md) |  | [optional] 
**Meta** | Pointer to [**Metadata**](Metadata.md) |  | [optional] 

## Methods

### NewListVulnerableAssetsResponse

`func NewListVulnerableAssetsResponse(data []Asset, ) *ListVulnerableAssetsResponse`

NewListVulnerableAssetsResponse instantiates a new ListVulnerableAssetsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListVulnerableAssetsResponseWithDefaults

`func NewListVulnerableAssetsResponseWithDefaults() *ListVulnerableAssetsResponse`

NewListVulnerableAssetsResponseWithDefaults instantiates a new ListVulnerableAssetsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListVulnerableAssetsResponse) GetData() []Asset`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListVulnerableAssetsResponse) GetDataOk() (*[]Asset, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListVulnerableAssetsResponse) SetData(v []Asset)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListVulnerableAssetsResponse) GetLinks() Links`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListVulnerableAssetsResponse) GetLinksOk() (*Links, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListVulnerableAssetsResponse) SetLinks(v Links)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListVulnerableAssetsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ListVulnerableAssetsResponse) GetMeta() Metadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListVulnerableAssetsResponse) GetMetaOk() (*Metadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListVulnerableAssetsResponse) SetMeta(v Metadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListVulnerableAssetsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


