# RUMApplication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RUMApplicationAttributes**](RUMApplicationAttributes.md) |  | 
**Id** | **string** | RUM application ID. | 
**Type** | [**RUMApplicationType**](RUMApplicationType.md) |  | [default to RUM_APPLICATION]

## Methods

### NewRUMApplication

`func NewRUMApplication(attributes RUMApplicationAttributes, id string, type_ RUMApplicationType, ) *RUMApplication`

NewRUMApplication instantiates a new RUMApplication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationWithDefaults

`func NewRUMApplicationWithDefaults() *RUMApplication`

NewRUMApplicationWithDefaults instantiates a new RUMApplication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RUMApplication) GetAttributes() RUMApplicationAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RUMApplication) GetAttributesOk() (*RUMApplicationAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RUMApplication) SetAttributes(v RUMApplicationAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RUMApplication) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RUMApplication) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RUMApplication) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RUMApplication) GetType() RUMApplicationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMApplication) GetTypeOk() (*RUMApplicationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMApplication) SetType(v RUMApplicationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


