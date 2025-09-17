# OpsgenieServiceCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomUrl** | Pointer to **string** | The custom URL for a custom region. | [optional] 
**Name** | **string** | The name for the Opsgenie service. | 
**OpsgenieApiKey** | **string** | The Opsgenie API key for your Opsgenie service. | 
**Region** | [**OpsgenieServiceRegionType**](OpsgenieServiceRegionType.md) |  | 

## Methods

### NewOpsgenieServiceCreateAttributes

`func NewOpsgenieServiceCreateAttributes(name string, opsgenieApiKey string, region OpsgenieServiceRegionType, ) *OpsgenieServiceCreateAttributes`

NewOpsgenieServiceCreateAttributes instantiates a new OpsgenieServiceCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServiceCreateAttributesWithDefaults

`func NewOpsgenieServiceCreateAttributesWithDefaults() *OpsgenieServiceCreateAttributes`

NewOpsgenieServiceCreateAttributesWithDefaults instantiates a new OpsgenieServiceCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomUrl

`func (o *OpsgenieServiceCreateAttributes) GetCustomUrl() string`

GetCustomUrl returns the CustomUrl field if non-nil, zero value otherwise.

### GetCustomUrlOk

`func (o *OpsgenieServiceCreateAttributes) GetCustomUrlOk() (*string, bool)`

GetCustomUrlOk returns a tuple with the CustomUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomUrl

`func (o *OpsgenieServiceCreateAttributes) SetCustomUrl(v string)`

SetCustomUrl sets CustomUrl field to given value.

### HasCustomUrl

`func (o *OpsgenieServiceCreateAttributes) HasCustomUrl() bool`

HasCustomUrl returns a boolean if a field has been set.

### GetName

`func (o *OpsgenieServiceCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpsgenieServiceCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpsgenieServiceCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetOpsgenieApiKey

`func (o *OpsgenieServiceCreateAttributes) GetOpsgenieApiKey() string`

GetOpsgenieApiKey returns the OpsgenieApiKey field if non-nil, zero value otherwise.

### GetOpsgenieApiKeyOk

`func (o *OpsgenieServiceCreateAttributes) GetOpsgenieApiKeyOk() (*string, bool)`

GetOpsgenieApiKeyOk returns a tuple with the OpsgenieApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpsgenieApiKey

`func (o *OpsgenieServiceCreateAttributes) SetOpsgenieApiKey(v string)`

SetOpsgenieApiKey sets OpsgenieApiKey field to given value.


### GetRegion

`func (o *OpsgenieServiceCreateAttributes) GetRegion() OpsgenieServiceRegionType`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *OpsgenieServiceCreateAttributes) GetRegionOk() (*OpsgenieServiceRegionType, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *OpsgenieServiceCreateAttributes) SetRegion(v OpsgenieServiceRegionType)`

SetRegion sets Region field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


