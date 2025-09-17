# AwsScanOptionsUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**AwsScanOptionsUpdateAttributes**](AwsScanOptionsUpdateAttributes.md) |  | 
**Id** | **string** | The ID of the AWS account. | 
**Type** | [**AwsScanOptionsType**](AwsScanOptionsType.md) |  | [default to AWS_SCAN_OPTIONS]

## Methods

### NewAwsScanOptionsUpdateData

`func NewAwsScanOptionsUpdateData(attributes AwsScanOptionsUpdateAttributes, id string, type_ AwsScanOptionsType, ) *AwsScanOptionsUpdateData`

NewAwsScanOptionsUpdateData instantiates a new AwsScanOptionsUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsScanOptionsUpdateDataWithDefaults

`func NewAwsScanOptionsUpdateDataWithDefaults() *AwsScanOptionsUpdateData`

NewAwsScanOptionsUpdateDataWithDefaults instantiates a new AwsScanOptionsUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AwsScanOptionsUpdateData) GetAttributes() AwsScanOptionsUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AwsScanOptionsUpdateData) GetAttributesOk() (*AwsScanOptionsUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AwsScanOptionsUpdateData) SetAttributes(v AwsScanOptionsUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *AwsScanOptionsUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AwsScanOptionsUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AwsScanOptionsUpdateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *AwsScanOptionsUpdateData) GetType() AwsScanOptionsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsScanOptionsUpdateData) GetTypeOk() (*AwsScanOptionsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsScanOptionsUpdateData) SetType(v AwsScanOptionsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


