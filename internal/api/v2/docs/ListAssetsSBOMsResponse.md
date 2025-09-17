# ListAssetsSBOMsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]SBOM**](SBOM.md) | List of assets SBOMs. | 
**Links** | Pointer to [**Links**](Links.md) |  | [optional] 
**Meta** | Pointer to [**Metadata**](Metadata.md) |  | [optional] 

## Methods

### NewListAssetsSBOMsResponse

`func NewListAssetsSBOMsResponse(data []SBOM, ) *ListAssetsSBOMsResponse`

NewListAssetsSBOMsResponse instantiates a new ListAssetsSBOMsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAssetsSBOMsResponseWithDefaults

`func NewListAssetsSBOMsResponseWithDefaults() *ListAssetsSBOMsResponse`

NewListAssetsSBOMsResponseWithDefaults instantiates a new ListAssetsSBOMsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAssetsSBOMsResponse) GetData() []SBOM`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAssetsSBOMsResponse) GetDataOk() (*[]SBOM, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAssetsSBOMsResponse) SetData(v []SBOM)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListAssetsSBOMsResponse) GetLinks() Links`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListAssetsSBOMsResponse) GetLinksOk() (*Links, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListAssetsSBOMsResponse) SetLinks(v Links)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListAssetsSBOMsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ListAssetsSBOMsResponse) GetMeta() Metadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListAssetsSBOMsResponse) GetMetaOk() (*Metadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListAssetsSBOMsResponse) SetMeta(v Metadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListAssetsSBOMsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


