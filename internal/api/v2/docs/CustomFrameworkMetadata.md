# CustomFrameworkMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CustomFrameworkWithoutRequirements**](CustomFrameworkWithoutRequirements.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the custom framework. | [optional] 
**Type** | Pointer to [**CustomFrameworkType**](CustomFrameworkType.md) |  | [optional] [default to CUSTOM_FRAMEWORK]

## Methods

### NewCustomFrameworkMetadata

`func NewCustomFrameworkMetadata() *CustomFrameworkMetadata`

NewCustomFrameworkMetadata instantiates a new CustomFrameworkMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomFrameworkMetadataWithDefaults

`func NewCustomFrameworkMetadataWithDefaults() *CustomFrameworkMetadata`

NewCustomFrameworkMetadataWithDefaults instantiates a new CustomFrameworkMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CustomFrameworkMetadata) GetAttributes() CustomFrameworkWithoutRequirements`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CustomFrameworkMetadata) GetAttributesOk() (*CustomFrameworkWithoutRequirements, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CustomFrameworkMetadata) SetAttributes(v CustomFrameworkWithoutRequirements)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CustomFrameworkMetadata) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CustomFrameworkMetadata) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CustomFrameworkMetadata) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CustomFrameworkMetadata) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CustomFrameworkMetadata) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CustomFrameworkMetadata) GetType() CustomFrameworkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomFrameworkMetadata) GetTypeOk() (*CustomFrameworkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomFrameworkMetadata) SetType(v CustomFrameworkType)`

SetType sets Type field to given value.

### HasType

`func (o *CustomFrameworkMetadata) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


