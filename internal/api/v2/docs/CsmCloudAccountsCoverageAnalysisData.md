# CsmCloudAccountsCoverageAnalysisData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CsmCloudAccountsCoverageAnalysisAttributes**](CsmCloudAccountsCoverageAnalysisAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of your organization. | [optional] 
**Type** | Pointer to **string** | The type of the resource. The value should always be &#x60;get_cloud_accounts_coverage_analysis_response_public_v0&#x60;. | [optional] [default to "get_cloud_accounts_coverage_analysis_response_public_v0"]

## Methods

### NewCsmCloudAccountsCoverageAnalysisData

`func NewCsmCloudAccountsCoverageAnalysisData() *CsmCloudAccountsCoverageAnalysisData`

NewCsmCloudAccountsCoverageAnalysisData instantiates a new CsmCloudAccountsCoverageAnalysisData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCsmCloudAccountsCoverageAnalysisDataWithDefaults

`func NewCsmCloudAccountsCoverageAnalysisDataWithDefaults() *CsmCloudAccountsCoverageAnalysisData`

NewCsmCloudAccountsCoverageAnalysisDataWithDefaults instantiates a new CsmCloudAccountsCoverageAnalysisData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CsmCloudAccountsCoverageAnalysisData) GetAttributes() CsmCloudAccountsCoverageAnalysisAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CsmCloudAccountsCoverageAnalysisData) GetAttributesOk() (*CsmCloudAccountsCoverageAnalysisAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CsmCloudAccountsCoverageAnalysisData) SetAttributes(v CsmCloudAccountsCoverageAnalysisAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CsmCloudAccountsCoverageAnalysisData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CsmCloudAccountsCoverageAnalysisData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CsmCloudAccountsCoverageAnalysisData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CsmCloudAccountsCoverageAnalysisData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CsmCloudAccountsCoverageAnalysisData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CsmCloudAccountsCoverageAnalysisData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CsmCloudAccountsCoverageAnalysisData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CsmCloudAccountsCoverageAnalysisData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CsmCloudAccountsCoverageAnalysisData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


