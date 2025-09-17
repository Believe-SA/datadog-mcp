# CsmHostsAndContainersCoverageAnalysisData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CsmHostsAndContainersCoverageAnalysisAttributes**](CsmHostsAndContainersCoverageAnalysisAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of your organization. | [optional] 
**Type** | Pointer to **string** | The type of the resource. The value should always be &#x60;get_hosts_and_containers_coverage_analysis_response_public_v0&#x60;. | [optional] [default to "get_hosts_and_containers_coverage_analysis_response_public_v0"]

## Methods

### NewCsmHostsAndContainersCoverageAnalysisData

`func NewCsmHostsAndContainersCoverageAnalysisData() *CsmHostsAndContainersCoverageAnalysisData`

NewCsmHostsAndContainersCoverageAnalysisData instantiates a new CsmHostsAndContainersCoverageAnalysisData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCsmHostsAndContainersCoverageAnalysisDataWithDefaults

`func NewCsmHostsAndContainersCoverageAnalysisDataWithDefaults() *CsmHostsAndContainersCoverageAnalysisData`

NewCsmHostsAndContainersCoverageAnalysisDataWithDefaults instantiates a new CsmHostsAndContainersCoverageAnalysisData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CsmHostsAndContainersCoverageAnalysisData) GetAttributes() CsmHostsAndContainersCoverageAnalysisAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CsmHostsAndContainersCoverageAnalysisData) GetAttributesOk() (*CsmHostsAndContainersCoverageAnalysisAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CsmHostsAndContainersCoverageAnalysisData) SetAttributes(v CsmHostsAndContainersCoverageAnalysisAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CsmHostsAndContainersCoverageAnalysisData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CsmHostsAndContainersCoverageAnalysisData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CsmHostsAndContainersCoverageAnalysisData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CsmHostsAndContainersCoverageAnalysisData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CsmHostsAndContainersCoverageAnalysisData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CsmHostsAndContainersCoverageAnalysisData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CsmHostsAndContainersCoverageAnalysisData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CsmHostsAndContainersCoverageAnalysisData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CsmHostsAndContainersCoverageAnalysisData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


