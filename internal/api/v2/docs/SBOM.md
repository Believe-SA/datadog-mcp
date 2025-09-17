# SBOM

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SBOMAttributes**](SBOMAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID for this SBOM (it is equivalent to the &#x60;asset_name&#x60; or &#x60;asset_name@repo_digest&#x60; (Image) | [optional] 
**Type** | Pointer to [**SBOMType**](SBOMType.md) |  | [optional] 

## Methods

### NewSBOM

`func NewSBOM() *SBOM`

NewSBOM instantiates a new SBOM object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSBOMWithDefaults

`func NewSBOMWithDefaults() *SBOM`

NewSBOMWithDefaults instantiates a new SBOM object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SBOM) GetAttributes() SBOMAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SBOM) GetAttributesOk() (*SBOMAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SBOM) SetAttributes(v SBOMAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SBOM) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SBOM) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SBOM) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SBOM) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SBOM) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SBOM) GetType() SBOMType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SBOM) GetTypeOk() (*SBOMType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SBOM) SetType(v SBOMType)`

SetType sets Type field to given value.

### HasType

`func (o *SBOM) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


