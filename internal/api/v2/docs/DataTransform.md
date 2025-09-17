# DataTransform

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the data transformer. | 
**Name** | **string** | A unique identifier for this data transformer. This name is also used to access the transformer&#39;s result throughout the app. | 
**Properties** | [**DataTransformProperties**](DataTransformProperties.md) |  | 
**Type** | [**DataTransformType**](DataTransformType.md) |  | [default to DATATRANSFORM]

## Methods

### NewDataTransform

`func NewDataTransform(id string, name string, properties DataTransformProperties, type_ DataTransformType, ) *DataTransform`

NewDataTransform instantiates a new DataTransform object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataTransformWithDefaults

`func NewDataTransformWithDefaults() *DataTransform`

NewDataTransformWithDefaults instantiates a new DataTransform object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DataTransform) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DataTransform) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DataTransform) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *DataTransform) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DataTransform) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DataTransform) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *DataTransform) GetProperties() DataTransformProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *DataTransform) GetPropertiesOk() (*DataTransformProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *DataTransform) SetProperties(v DataTransformProperties)`

SetProperties sets Properties field to given value.


### GetType

`func (o *DataTransform) GetType() DataTransformType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DataTransform) GetTypeOk() (*DataTransformType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DataTransform) SetType(v DataTransformType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


