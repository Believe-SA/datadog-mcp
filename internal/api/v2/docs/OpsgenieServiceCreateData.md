# OpsgenieServiceCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**OpsgenieServiceCreateAttributes**](OpsgenieServiceCreateAttributes.md) |  | 
**Type** | [**OpsgenieServiceType**](OpsgenieServiceType.md) |  | [default to OPSGENIE_SERVICE]

## Methods

### NewOpsgenieServiceCreateData

`func NewOpsgenieServiceCreateData(attributes OpsgenieServiceCreateAttributes, type_ OpsgenieServiceType, ) *OpsgenieServiceCreateData`

NewOpsgenieServiceCreateData instantiates a new OpsgenieServiceCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServiceCreateDataWithDefaults

`func NewOpsgenieServiceCreateDataWithDefaults() *OpsgenieServiceCreateData`

NewOpsgenieServiceCreateDataWithDefaults instantiates a new OpsgenieServiceCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OpsgenieServiceCreateData) GetAttributes() OpsgenieServiceCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OpsgenieServiceCreateData) GetAttributesOk() (*OpsgenieServiceCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OpsgenieServiceCreateData) SetAttributes(v OpsgenieServiceCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *OpsgenieServiceCreateData) GetType() OpsgenieServiceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpsgenieServiceCreateData) GetTypeOk() (*OpsgenieServiceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpsgenieServiceCreateData) SetType(v OpsgenieServiceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


