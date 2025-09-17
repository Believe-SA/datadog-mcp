# OpsgenieServiceResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomUrl** | Pointer to **NullableString** | The custom URL for a custom region. | [optional] 
**Name** | Pointer to **string** | The name for the Opsgenie service. | [optional] 
**Region** | Pointer to [**OpsgenieServiceRegionType**](OpsgenieServiceRegionType.md) |  | [optional] 

## Methods

### NewOpsgenieServiceResponseAttributes

`func NewOpsgenieServiceResponseAttributes() *OpsgenieServiceResponseAttributes`

NewOpsgenieServiceResponseAttributes instantiates a new OpsgenieServiceResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServiceResponseAttributesWithDefaults

`func NewOpsgenieServiceResponseAttributesWithDefaults() *OpsgenieServiceResponseAttributes`

NewOpsgenieServiceResponseAttributesWithDefaults instantiates a new OpsgenieServiceResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomUrl

`func (o *OpsgenieServiceResponseAttributes) GetCustomUrl() string`

GetCustomUrl returns the CustomUrl field if non-nil, zero value otherwise.

### GetCustomUrlOk

`func (o *OpsgenieServiceResponseAttributes) GetCustomUrlOk() (*string, bool)`

GetCustomUrlOk returns a tuple with the CustomUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomUrl

`func (o *OpsgenieServiceResponseAttributes) SetCustomUrl(v string)`

SetCustomUrl sets CustomUrl field to given value.

### HasCustomUrl

`func (o *OpsgenieServiceResponseAttributes) HasCustomUrl() bool`

HasCustomUrl returns a boolean if a field has been set.

### SetCustomUrlNil

`func (o *OpsgenieServiceResponseAttributes) SetCustomUrlNil(b bool)`

 SetCustomUrlNil sets the value for CustomUrl to be an explicit nil

### UnsetCustomUrl
`func (o *OpsgenieServiceResponseAttributes) UnsetCustomUrl()`

UnsetCustomUrl ensures that no value is present for CustomUrl, not even an explicit nil
### GetName

`func (o *OpsgenieServiceResponseAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpsgenieServiceResponseAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpsgenieServiceResponseAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OpsgenieServiceResponseAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRegion

`func (o *OpsgenieServiceResponseAttributes) GetRegion() OpsgenieServiceRegionType`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *OpsgenieServiceResponseAttributes) GetRegionOk() (*OpsgenieServiceRegionType, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *OpsgenieServiceResponseAttributes) SetRegion(v OpsgenieServiceRegionType)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *OpsgenieServiceResponseAttributes) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


