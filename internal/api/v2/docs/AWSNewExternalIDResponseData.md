# AWSNewExternalIDResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AWSNewExternalIDResponseAttributes**](AWSNewExternalIDResponseAttributes.md) |  | [optional] 
**Id** | **string** | The &#x60;AWSNewExternalIDResponseData&#x60; &#x60;id&#x60;. | [default to "external_id"]
**Type** | [**AWSNewExternalIDResponseDataType**](AWSNewExternalIDResponseDataType.md) |  | [default to EXTERNAL_ID]

## Methods

### NewAWSNewExternalIDResponseData

`func NewAWSNewExternalIDResponseData(id string, type_ AWSNewExternalIDResponseDataType, ) *AWSNewExternalIDResponseData`

NewAWSNewExternalIDResponseData instantiates a new AWSNewExternalIDResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSNewExternalIDResponseDataWithDefaults

`func NewAWSNewExternalIDResponseDataWithDefaults() *AWSNewExternalIDResponseData`

NewAWSNewExternalIDResponseDataWithDefaults instantiates a new AWSNewExternalIDResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AWSNewExternalIDResponseData) GetAttributes() AWSNewExternalIDResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AWSNewExternalIDResponseData) GetAttributesOk() (*AWSNewExternalIDResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AWSNewExternalIDResponseData) SetAttributes(v AWSNewExternalIDResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AWSNewExternalIDResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AWSNewExternalIDResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AWSNewExternalIDResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AWSNewExternalIDResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *AWSNewExternalIDResponseData) GetType() AWSNewExternalIDResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSNewExternalIDResponseData) GetTypeOk() (*AWSNewExternalIDResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSNewExternalIDResponseData) SetType(v AWSNewExternalIDResponseDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


