# CsmServerlessCoverageAnalysisData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CsmServerlessCoverageAnalysisAttributes**](CsmServerlessCoverageAnalysisAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of your organization. | [optional] 
**Type** | Pointer to **string** | The type of the resource. The value should always be &#x60;get_serverless_coverage_analysis_response_public_v0&#x60;. | [optional] [default to "get_serverless_coverage_analysis_response_public_v0"]

## Methods

### NewCsmServerlessCoverageAnalysisData

`func NewCsmServerlessCoverageAnalysisData() *CsmServerlessCoverageAnalysisData`

NewCsmServerlessCoverageAnalysisData instantiates a new CsmServerlessCoverageAnalysisData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCsmServerlessCoverageAnalysisDataWithDefaults

`func NewCsmServerlessCoverageAnalysisDataWithDefaults() *CsmServerlessCoverageAnalysisData`

NewCsmServerlessCoverageAnalysisDataWithDefaults instantiates a new CsmServerlessCoverageAnalysisData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CsmServerlessCoverageAnalysisData) GetAttributes() CsmServerlessCoverageAnalysisAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CsmServerlessCoverageAnalysisData) GetAttributesOk() (*CsmServerlessCoverageAnalysisAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CsmServerlessCoverageAnalysisData) SetAttributes(v CsmServerlessCoverageAnalysisAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CsmServerlessCoverageAnalysisData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CsmServerlessCoverageAnalysisData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CsmServerlessCoverageAnalysisData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CsmServerlessCoverageAnalysisData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CsmServerlessCoverageAnalysisData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CsmServerlessCoverageAnalysisData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CsmServerlessCoverageAnalysisData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CsmServerlessCoverageAnalysisData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CsmServerlessCoverageAnalysisData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


