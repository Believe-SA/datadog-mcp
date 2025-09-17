# FullCustomFrameworkData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**FullCustomFrameworkDataAttributes**](FullCustomFrameworkDataAttributes.md) |  | 
**Id** | **string** | The ID of the custom framework. | 
**Type** | [**CustomFrameworkType**](CustomFrameworkType.md) |  | [default to CUSTOM_FRAMEWORK]

## Methods

### NewFullCustomFrameworkData

`func NewFullCustomFrameworkData(attributes FullCustomFrameworkDataAttributes, id string, type_ CustomFrameworkType, ) *FullCustomFrameworkData`

NewFullCustomFrameworkData instantiates a new FullCustomFrameworkData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFullCustomFrameworkDataWithDefaults

`func NewFullCustomFrameworkDataWithDefaults() *FullCustomFrameworkData`

NewFullCustomFrameworkDataWithDefaults instantiates a new FullCustomFrameworkData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *FullCustomFrameworkData) GetAttributes() FullCustomFrameworkDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *FullCustomFrameworkData) GetAttributesOk() (*FullCustomFrameworkDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *FullCustomFrameworkData) SetAttributes(v FullCustomFrameworkDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *FullCustomFrameworkData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *FullCustomFrameworkData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *FullCustomFrameworkData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *FullCustomFrameworkData) GetType() CustomFrameworkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FullCustomFrameworkData) GetTypeOk() (*CustomFrameworkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FullCustomFrameworkData) SetType(v CustomFrameworkType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


