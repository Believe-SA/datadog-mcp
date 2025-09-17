# AWSAccountCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**AWSAccountCreateRequestAttributes**](AWSAccountCreateRequestAttributes.md) |  | 
**Type** | [**AWSAccountType**](AWSAccountType.md) |  | [default to ACCOUNT]

## Methods

### NewAWSAccountCreateRequestData

`func NewAWSAccountCreateRequestData(attributes AWSAccountCreateRequestAttributes, type_ AWSAccountType, ) *AWSAccountCreateRequestData`

NewAWSAccountCreateRequestData instantiates a new AWSAccountCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAccountCreateRequestDataWithDefaults

`func NewAWSAccountCreateRequestDataWithDefaults() *AWSAccountCreateRequestData`

NewAWSAccountCreateRequestDataWithDefaults instantiates a new AWSAccountCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AWSAccountCreateRequestData) GetAttributes() AWSAccountCreateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AWSAccountCreateRequestData) GetAttributesOk() (*AWSAccountCreateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AWSAccountCreateRequestData) SetAttributes(v AWSAccountCreateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *AWSAccountCreateRequestData) GetType() AWSAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSAccountCreateRequestData) GetTypeOk() (*AWSAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSAccountCreateRequestData) SetType(v AWSAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


