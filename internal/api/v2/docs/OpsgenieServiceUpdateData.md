# OpsgenieServiceUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**OpsgenieServiceUpdateAttributes**](OpsgenieServiceUpdateAttributes.md) |  | 
**Id** | **string** | The ID of the Opsgenie service. | 
**Type** | [**OpsgenieServiceType**](OpsgenieServiceType.md) |  | [default to OPSGENIE_SERVICE]

## Methods

### NewOpsgenieServiceUpdateData

`func NewOpsgenieServiceUpdateData(attributes OpsgenieServiceUpdateAttributes, id string, type_ OpsgenieServiceType, ) *OpsgenieServiceUpdateData`

NewOpsgenieServiceUpdateData instantiates a new OpsgenieServiceUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServiceUpdateDataWithDefaults

`func NewOpsgenieServiceUpdateDataWithDefaults() *OpsgenieServiceUpdateData`

NewOpsgenieServiceUpdateDataWithDefaults instantiates a new OpsgenieServiceUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OpsgenieServiceUpdateData) GetAttributes() OpsgenieServiceUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OpsgenieServiceUpdateData) GetAttributesOk() (*OpsgenieServiceUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OpsgenieServiceUpdateData) SetAttributes(v OpsgenieServiceUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *OpsgenieServiceUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpsgenieServiceUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpsgenieServiceUpdateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *OpsgenieServiceUpdateData) GetType() OpsgenieServiceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpsgenieServiceUpdateData) GetTypeOk() (*OpsgenieServiceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpsgenieServiceUpdateData) SetType(v OpsgenieServiceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


