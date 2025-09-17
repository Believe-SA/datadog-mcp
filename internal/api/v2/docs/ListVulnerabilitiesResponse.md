# ListVulnerabilitiesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]Vulnerability**](Vulnerability.md) | List of vulnerabilities. | 
**Links** | Pointer to [**Links**](Links.md) |  | [optional] 
**Meta** | Pointer to [**Metadata**](Metadata.md) |  | [optional] 

## Methods

### NewListVulnerabilitiesResponse

`func NewListVulnerabilitiesResponse(data []Vulnerability, ) *ListVulnerabilitiesResponse`

NewListVulnerabilitiesResponse instantiates a new ListVulnerabilitiesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListVulnerabilitiesResponseWithDefaults

`func NewListVulnerabilitiesResponseWithDefaults() *ListVulnerabilitiesResponse`

NewListVulnerabilitiesResponseWithDefaults instantiates a new ListVulnerabilitiesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListVulnerabilitiesResponse) GetData() []Vulnerability`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListVulnerabilitiesResponse) GetDataOk() (*[]Vulnerability, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListVulnerabilitiesResponse) SetData(v []Vulnerability)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListVulnerabilitiesResponse) GetLinks() Links`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListVulnerabilitiesResponse) GetLinksOk() (*Links, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListVulnerabilitiesResponse) SetLinks(v Links)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListVulnerabilitiesResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ListVulnerabilitiesResponse) GetMeta() Metadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListVulnerabilitiesResponse) GetMetaOk() (*Metadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListVulnerabilitiesResponse) SetMeta(v Metadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListVulnerabilitiesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


