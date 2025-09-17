# OpsgenieServiceResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**OpsgenieServiceResponseAttributes**](OpsgenieServiceResponseAttributes.md) |  | 
**Id** | **string** | The ID of the Opsgenie service. | 
**Type** | [**OpsgenieServiceType**](OpsgenieServiceType.md) |  | [default to OPSGENIE_SERVICE]

## Methods

### NewOpsgenieServiceResponseData

`func NewOpsgenieServiceResponseData(attributes OpsgenieServiceResponseAttributes, id string, type_ OpsgenieServiceType, ) *OpsgenieServiceResponseData`

NewOpsgenieServiceResponseData instantiates a new OpsgenieServiceResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServiceResponseDataWithDefaults

`func NewOpsgenieServiceResponseDataWithDefaults() *OpsgenieServiceResponseData`

NewOpsgenieServiceResponseDataWithDefaults instantiates a new OpsgenieServiceResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OpsgenieServiceResponseData) GetAttributes() OpsgenieServiceResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OpsgenieServiceResponseData) GetAttributesOk() (*OpsgenieServiceResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OpsgenieServiceResponseData) SetAttributes(v OpsgenieServiceResponseAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *OpsgenieServiceResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpsgenieServiceResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpsgenieServiceResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *OpsgenieServiceResponseData) GetType() OpsgenieServiceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpsgenieServiceResponseData) GetTypeOk() (*OpsgenieServiceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpsgenieServiceResponseData) SetType(v OpsgenieServiceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


