# OpsgenieServiceUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomUrl** | Pointer to **NullableString** | The custom URL for a custom region. | [optional] 
**Name** | Pointer to **string** | The name for the Opsgenie service. | [optional] 
**OpsgenieApiKey** | Pointer to **string** | The Opsgenie API key for your Opsgenie service. | [optional] 
**Region** | Pointer to [**OpsgenieServiceRegionType**](OpsgenieServiceRegionType.md) |  | [optional] 

## Methods

### NewOpsgenieServiceUpdateAttributes

`func NewOpsgenieServiceUpdateAttributes() *OpsgenieServiceUpdateAttributes`

NewOpsgenieServiceUpdateAttributes instantiates a new OpsgenieServiceUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServiceUpdateAttributesWithDefaults

`func NewOpsgenieServiceUpdateAttributesWithDefaults() *OpsgenieServiceUpdateAttributes`

NewOpsgenieServiceUpdateAttributesWithDefaults instantiates a new OpsgenieServiceUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomUrl

`func (o *OpsgenieServiceUpdateAttributes) GetCustomUrl() string`

GetCustomUrl returns the CustomUrl field if non-nil, zero value otherwise.

### GetCustomUrlOk

`func (o *OpsgenieServiceUpdateAttributes) GetCustomUrlOk() (*string, bool)`

GetCustomUrlOk returns a tuple with the CustomUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomUrl

`func (o *OpsgenieServiceUpdateAttributes) SetCustomUrl(v string)`

SetCustomUrl sets CustomUrl field to given value.

### HasCustomUrl

`func (o *OpsgenieServiceUpdateAttributes) HasCustomUrl() bool`

HasCustomUrl returns a boolean if a field has been set.

### SetCustomUrlNil

`func (o *OpsgenieServiceUpdateAttributes) SetCustomUrlNil(b bool)`

 SetCustomUrlNil sets the value for CustomUrl to be an explicit nil

### UnsetCustomUrl
`func (o *OpsgenieServiceUpdateAttributes) UnsetCustomUrl()`

UnsetCustomUrl ensures that no value is present for CustomUrl, not even an explicit nil
### GetName

`func (o *OpsgenieServiceUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpsgenieServiceUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpsgenieServiceUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OpsgenieServiceUpdateAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOpsgenieApiKey

`func (o *OpsgenieServiceUpdateAttributes) GetOpsgenieApiKey() string`

GetOpsgenieApiKey returns the OpsgenieApiKey field if non-nil, zero value otherwise.

### GetOpsgenieApiKeyOk

`func (o *OpsgenieServiceUpdateAttributes) GetOpsgenieApiKeyOk() (*string, bool)`

GetOpsgenieApiKeyOk returns a tuple with the OpsgenieApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpsgenieApiKey

`func (o *OpsgenieServiceUpdateAttributes) SetOpsgenieApiKey(v string)`

SetOpsgenieApiKey sets OpsgenieApiKey field to given value.

### HasOpsgenieApiKey

`func (o *OpsgenieServiceUpdateAttributes) HasOpsgenieApiKey() bool`

HasOpsgenieApiKey returns a boolean if a field has been set.

### GetRegion

`func (o *OpsgenieServiceUpdateAttributes) GetRegion() OpsgenieServiceRegionType`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *OpsgenieServiceUpdateAttributes) GetRegionOk() (*OpsgenieServiceRegionType, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *OpsgenieServiceUpdateAttributes) SetRegion(v OpsgenieServiceRegionType)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *OpsgenieServiceUpdateAttributes) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


