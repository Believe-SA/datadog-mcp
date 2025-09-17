# AWSNamespacesResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AWSNamespacesResponseAttributes**](AWSNamespacesResponseAttributes.md) |  | [optional] 
**Id** | **string** | The &#x60;AWSNamespacesResponseData&#x60; &#x60;id&#x60;. | [default to "namespaces"]
**Type** | [**AWSNamespacesResponseDataType**](AWSNamespacesResponseDataType.md) |  | [default to NAMESPACES]

## Methods

### NewAWSNamespacesResponseData

`func NewAWSNamespacesResponseData(id string, type_ AWSNamespacesResponseDataType, ) *AWSNamespacesResponseData`

NewAWSNamespacesResponseData instantiates a new AWSNamespacesResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSNamespacesResponseDataWithDefaults

`func NewAWSNamespacesResponseDataWithDefaults() *AWSNamespacesResponseData`

NewAWSNamespacesResponseDataWithDefaults instantiates a new AWSNamespacesResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AWSNamespacesResponseData) GetAttributes() AWSNamespacesResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AWSNamespacesResponseData) GetAttributesOk() (*AWSNamespacesResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AWSNamespacesResponseData) SetAttributes(v AWSNamespacesResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AWSNamespacesResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AWSNamespacesResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AWSNamespacesResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AWSNamespacesResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *AWSNamespacesResponseData) GetType() AWSNamespacesResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSNamespacesResponseData) GetTypeOk() (*AWSNamespacesResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSNamespacesResponseData) SetType(v AWSNamespacesResponseDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


