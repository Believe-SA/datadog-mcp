# Annotation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Display** | [**AnnotationDisplay**](AnnotationDisplay.md) |  | 
**Id** | **string** | The &#x60;Annotation&#x60; &#x60;id&#x60;. | 
**MarkdownTextAnnotation** | [**AnnotationMarkdownTextAnnotation**](AnnotationMarkdownTextAnnotation.md) |  | 

## Methods

### NewAnnotation

`func NewAnnotation(display AnnotationDisplay, id string, markdownTextAnnotation AnnotationMarkdownTextAnnotation, ) *Annotation`

NewAnnotation instantiates a new Annotation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnnotationWithDefaults

`func NewAnnotationWithDefaults() *Annotation`

NewAnnotationWithDefaults instantiates a new Annotation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplay

`func (o *Annotation) GetDisplay() AnnotationDisplay`

GetDisplay returns the Display field if non-nil, zero value otherwise.

### GetDisplayOk

`func (o *Annotation) GetDisplayOk() (*AnnotationDisplay, bool)`

GetDisplayOk returns a tuple with the Display field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplay

`func (o *Annotation) SetDisplay(v AnnotationDisplay)`

SetDisplay sets Display field to given value.


### GetId

`func (o *Annotation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Annotation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Annotation) SetId(v string)`

SetId sets Id field to given value.


### GetMarkdownTextAnnotation

`func (o *Annotation) GetMarkdownTextAnnotation() AnnotationMarkdownTextAnnotation`

GetMarkdownTextAnnotation returns the MarkdownTextAnnotation field if non-nil, zero value otherwise.

### GetMarkdownTextAnnotationOk

`func (o *Annotation) GetMarkdownTextAnnotationOk() (*AnnotationMarkdownTextAnnotation, bool)`

GetMarkdownTextAnnotationOk returns a tuple with the MarkdownTextAnnotation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkdownTextAnnotation

`func (o *Annotation) SetMarkdownTextAnnotation(v AnnotationMarkdownTextAnnotation)`

SetMarkdownTextAnnotation sets MarkdownTextAnnotation field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


