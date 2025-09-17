# AWSIntegrationIamPermissionsResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AWSIntegrationIamPermissionsResponseAttributes**](AWSIntegrationIamPermissionsResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The &#x60;AWSIntegrationIamPermissionsResponseData&#x60; &#x60;id&#x60;. | [optional] [default to "permissions"]
**Type** | Pointer to [**AWSIntegrationIamPermissionsResponseDataType**](AWSIntegrationIamPermissionsResponseDataType.md) |  | [optional] [default to PERMISSIONS]

## Methods

### NewAWSIntegrationIamPermissionsResponseData

`func NewAWSIntegrationIamPermissionsResponseData() *AWSIntegrationIamPermissionsResponseData`

NewAWSIntegrationIamPermissionsResponseData instantiates a new AWSIntegrationIamPermissionsResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSIntegrationIamPermissionsResponseDataWithDefaults

`func NewAWSIntegrationIamPermissionsResponseDataWithDefaults() *AWSIntegrationIamPermissionsResponseData`

NewAWSIntegrationIamPermissionsResponseDataWithDefaults instantiates a new AWSIntegrationIamPermissionsResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AWSIntegrationIamPermissionsResponseData) GetAttributes() AWSIntegrationIamPermissionsResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AWSIntegrationIamPermissionsResponseData) GetAttributesOk() (*AWSIntegrationIamPermissionsResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AWSIntegrationIamPermissionsResponseData) SetAttributes(v AWSIntegrationIamPermissionsResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AWSIntegrationIamPermissionsResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AWSIntegrationIamPermissionsResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AWSIntegrationIamPermissionsResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AWSIntegrationIamPermissionsResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AWSIntegrationIamPermissionsResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AWSIntegrationIamPermissionsResponseData) GetType() AWSIntegrationIamPermissionsResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSIntegrationIamPermissionsResponseData) GetTypeOk() (*AWSIntegrationIamPermissionsResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSIntegrationIamPermissionsResponseData) SetType(v AWSIntegrationIamPermissionsResponseDataType)`

SetType sets Type field to given value.

### HasType

`func (o *AWSIntegrationIamPermissionsResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


