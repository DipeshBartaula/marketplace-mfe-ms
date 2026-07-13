import React, { useEffect, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { ChevronLeft, ChevronRight, Image as ImageIcon, Loader2, UploadCloud, X } from 'lucide-react'
import { toast } from 'sonner'
import { RequireSignIn } from '../components/auth/RequireSignIn'
import { Button } from '../components/ui/button'
import { type ShellProps, useShellAuth } from '../lib/shellAuth'
import { listingService } from '../services/listingService'
import type { TaxonomyOption } from '../types/listing'
import type { ListingImageValue } from '../types/listingForm'

const listingSchema = z.object({
  title: z.string().min(1, 'Title is required'),
  categoryId: z.number().int().positive('Category is required'),
  materialId: z.number().int().positive('Material is required'),
  price: z.number({ error: 'Price must be a number' }).finite('Price must be a number').min(0, 'Price must be positive'),
  condition: z.string().min(1, 'Condition is required'),
  location: z.string().min(1, 'Location is required'),
  description: z.string().min(10, 'Description must be at least 10 characters'),
  images: z.array(z.object({
    url: z.string().min(1),
    file: z.any().optional(),
    name: z.string().optional(),
  })).min(1, 'At least one image is required'),
})

type ListingFormData = z.infer<typeof listingSchema>

const conditionOptions = ['New', 'Excellent', 'Good', 'Fair']
const defaultValues: ListingFormData = {
  title: '',
  categoryId: 0,
  materialId: 0,
  price: 0.00,
  condition: '',
  location: '',
  description: '',
  images: [],
}

const revokePreview = (image?: ListingImageValue) => {
  if (image?.file && image.url.startsWith('blob:')) {
    URL.revokeObjectURL(image.url)
  }
}

export default function AddEditListing({ shellProps }: { shellProps?: ShellProps }) {
  const { id } = useParams()
  const navigate = useNavigate()
  const isEditMode = Boolean(id)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const imageCleanupRef = useRef<ListingImageValue[]>([])
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [pageError, setPageError] = useState<string | null>(null)
  const [categories, setCategories] = useState<TaxonomyOption[]>([])
  const [materials, setMaterials] = useState<TaxonomyOption[]>([])
  const [carouselOpen, setCarouselOpen] = useState(false)
  const [currentImageIndex, setCurrentImageIndex] = useState(0)
  const { isAuthenticated, isAuthLoading } = useShellAuth(shellProps)

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    watch,
    formState: { errors },
  } = useForm<ListingFormData>({
    resolver: zodResolver(listingSchema),
    defaultValues,
  })

  const watchImages = watch('images')

  useEffect(() => {
    imageCleanupRef.current = watchImages
  }, [watchImages])

  useEffect(() => {
    return () => {
      imageCleanupRef.current.forEach((image) => revokePreview(image))
    }
  }, [])

  useEffect(() => {
    if (isAuthLoading) return
    if (!isAuthenticated) {
      imageCleanupRef.current.forEach((image) => revokePreview(image))
      imageCleanupRef.current = []
      reset(defaultValues)
      setCategories([])
      setMaterials([])
      setPageError(null)
      setCarouselOpen(false)
      setCurrentImageIndex(0)
      setLoading(false)
      return
    }

    let mounted = true

    const loadPage = async () => {
      setLoading(true)
      setPageError(null)

      try {
        const [categoryData, materialData, listing] = await Promise.all([
          listingService.getCategories(),
          listingService.getMaterials(),
          isEditMode && id ? listingService.getListingById(id) : Promise.resolve(null),
        ])

        if (!mounted) return

        setCategories(categoryData)
        setMaterials(materialData)

        if (listing) {
          setValue('title', listing.title)
          setValue('categoryId', listing.categoryId)
          setValue('materialId', listing.materialId)
          setValue('price', listing.price)
          setValue('condition', listing.condition)
          setValue('location', listing.location)
          setValue('description', listing.description)
          setValue(
            'images',
            listing.images.map((url) => ({ url })),
            { shouldValidate: true },
          )
        }
      } catch (error) {
        if (!mounted) return

        const message = error instanceof Error ? error.message : 'Failed to load listing form.'
        setPageError(message)
      } finally {
        if (mounted) {
          setLoading(false)
        }
      }
    }

    void loadPage()

    return () => {
      mounted = false
    }
  }, [id, isAuthenticated, isAuthLoading, isEditMode, reset, setValue])

  const onSubmit = async (data: ListingFormData) => {
    setSubmitting(true)
    setPageError(null)

    try {
      if (isEditMode && id) {
        const updatedListing = await listingService.updateListing(id, data)
        toast.success(`Updated "${updatedListing.title}" successfully`, {
          position: 'bottom-right',
        })
        navigate(`/${updatedListing.id}`)
        return
      }

      const newListing = await listingService.createListing(data)
      toast.success(`Created "${newListing.title}" successfully`, {
        position: 'bottom-right',
      })
      navigate(`/${newListing.id}`)
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to save listing.'
      setPageError(message)
      toast.error(message, {
        position: 'bottom-right',
      })
      setSubmitting(false)
    }
  }

  const handleImageUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!e.target.files?.length) return

    const newImages = Array.from(e.target.files).map((file) => ({
      url: URL.createObjectURL(file),
      file,
      name: file.name,
    }))

    setValue('images', [...watchImages, ...newImages], { shouldValidate: true })
    e.target.value = ''
  }

  const removeImage = (indexToRemove: number) => {
    const imageToRemove = watchImages[indexToRemove]
    revokePreview(imageToRemove)

    setValue(
      'images',
      watchImages.filter((_, index) => index !== indexToRemove),
      { shouldValidate: true },
    )
  }

  const openCarousel = (index: number) => {
    setCurrentImageIndex(index)
    setCarouselOpen(true)
  }

  const nextImage = () => {
    setCurrentImageIndex((prev) => (prev + 1) % watchImages.length)
  }

  const prevImage = () => {
    setCurrentImageIndex((prev) => (prev - 1 + watchImages.length) % watchImages.length)
  }

  if (isAuthLoading || loading) {
    return (
      <div className="min-h-screen bg-background text-foreground flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    )
  }

  if (!isAuthenticated) {
    return (
      <RequireSignIn
        shellProps={shellProps}
        title="Sign in to create or edit listings"
        description="Posting inventory is a protected action, so we need your authenticated seller session before saving anything."
      />
    )
  }

  const inputClassName =
    'flex h-12 w-full rounded-md border border-input bg-background px-4 py-2 text-base ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:border-primary disabled:cursor-not-allowed disabled:opacity-50 transition-colors'
  const labelClassName = 'block text-sm font-semibold text-foreground mb-2'
  const errorClassName = 'text-sm text-destructive mt-1 font-medium'

  return (
    <div className="min-h-screen bg-background text-foreground font-sans">
      <main className="max-w-4xl mx-auto px-6 py-10 md:py-16">
        <div className="mb-10">
          <p className="text-xs font-semibold tracking-wider text-muted-foreground mb-3 uppercase">
            {isEditMode ? 'Edit Listing' : 'New Listing'}
          </p>
          <h1 className="text-4xl md:text-5xl font-serif font-bold text-foreground leading-tight">
            {isEditMode ? 'Update your product' : 'Sell your product'}
          </h1>
        </div>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-8">
          <div className="space-y-4 bg-card p-6 rounded-xl border border-border">
            <h2 className="text-xl font-serif font-bold text-foreground flex items-center gap-2">
              <ImageIcon className="w-5 h-5 text-primary" /> Product Images
            </h2>
            <p className="text-sm text-muted-foreground">Add at least one image to show off your product.</p>

            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-4">
              {watchImages.map((img, idx) => (
                <div key={`${img.url}-${idx}`} className="relative aspect-square rounded-lg overflow-hidden border border-border group cursor-pointer">
                  <img src={img.url} alt={`Preview ${idx + 1}`} className="w-full h-full object-cover" />
                  <div
                    className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center"
                    onClick={() => openCarousel(idx)}
                  >
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        removeImage(idx)
                      }}
                      className="p-2 bg-destructive text-destructive-foreground rounded-full hover:scale-110 transition-transform cursor-pointer shadow-lg"
                    >
                      <X className="w-4 h-4" />
                    </button>
                  </div>
                </div>
              ))}

              <div
                onClick={() => fileInputRef.current?.click()}
                className="aspect-square rounded-lg border-2 border-dashed border-muted-foreground/40 bg-muted/30 flex flex-col items-center justify-center cursor-pointer hover:border-primary hover:bg-primary/5 transition-colors group"
              >
                <UploadCloud className="w-8 h-8 text-muted-foreground group-hover:text-primary mb-2 transition-colors" />
                <span className="text-sm font-medium text-muted-foreground group-hover:text-primary transition-colors">Upload</span>
                <input
                  type="file"
                  ref={fileInputRef}
                  className="hidden"
                  multiple
                  accept="image/*"
                  onClick={(e) => e.stopPropagation()}
                  onChange={handleImageUpload}
                />
              </div>
            </div>
            {errors.images && <p className={errorClassName}>{errors.images.message}</p>}
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
            <div className="space-y-6">
              <div>
                <label htmlFor="title" className={labelClassName}>Title</label>
                <input
                  id="title"
                  type="text"
                  placeholder="What are you selling?"
                  className={inputClassName}
                  {...register('title')}
                />
                {errors.title && <p className={errorClassName}>{errors.title.message}</p>}
              </div>

              <div>
                <label htmlFor="categoryId" className={labelClassName}>Category</label>
                <select
                  id="categoryId"
                  className={inputClassName}
                  {...register('categoryId', { valueAsNumber: true })}
                >
                  <option value={0}>Select a category...</option>
                  {categories.map((category) => (
                    <option key={category.id} value={category.id}>
                      {category.name}
                    </option>
                  ))}
                </select>
                {errors.categoryId && <p className={errorClassName}>{errors.categoryId.message}</p>}
              </div>

              <div>
                <label htmlFor="materialId" className={labelClassName}>Material</label>
                <select
                  id="materialId"
                  className={inputClassName}
                  {...register('materialId', { valueAsNumber: true })}
                >
                  <option value={0}>Select a material...</option>
                  {materials.map((material) => (
                    <option key={material.id} value={material.id}>
                      {material.name}
                    </option>
                  ))}
                </select>
                {errors.materialId && <p className={errorClassName}>{errors.materialId.message}</p>}
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label htmlFor="price" className={labelClassName}>Price (€)</label>
                  <input
                    id="price"
                    type="number"
                    step="0.01"
                    placeholder="0.00"
                    className={inputClassName}
                    {...register('price', { valueAsNumber: true })}
                  />
                  {errors.price && <p className={errorClassName}>{errors.price.message}</p>}
                </div>
                <div>
                  <label htmlFor="condition" className={labelClassName}>Condition</label>
                  <select id="condition" className={inputClassName} {...register('condition')}>
                    <option value="">Select...</option>
                    {conditionOptions.map((condition) => (
                      <option key={condition} value={condition}>
                        {condition}
                      </option>
                    ))}
                  </select>
                  {errors.condition && <p className={errorClassName}>{errors.condition.message}</p>}
                </div>
              </div>
            </div>

            <div className="space-y-6">
              <div>
                <label htmlFor="location" className={labelClassName}>Location</label>
                <input
                  id="location"
                  type="text"
                  placeholder="e.g. Berlin, Germany"
                  className={inputClassName}
                  {...register('location')}
                />
                {errors.location && <p className={errorClassName}>{errors.location.message}</p>}
              </div>

              <div>
                <label htmlFor="description" className={labelClassName}>Description</label>
                <textarea
                  id="description"
                  placeholder="Describe your item in detail..."
                  className={`${inputClassName} min-h-[140px] py-3 resize-y`}
                  {...register('description')}
                />
                {errors.description && <p className={errorClassName}>{errors.description.message}</p>}
              </div>
            </div>
          </div>

          {pageError && (
            <div className="rounded-lg border border-destructive/20 bg-destructive/5 px-4 py-3 text-sm text-destructive">
              {pageError}
            </div>
          )}

          <div className="pt-6 border-t border-border flex items-center justify-end gap-4">
            <Button
              type="button"
              variant="outline"
              onClick={() => navigate(-1)}
              disabled={submitting}
              className="px-8"
            >
              Cancel
            </Button>
            <Button
              type="submit"
              disabled={submitting}
              className="px-8 bg-primary hover:bg-primary/90 text-primary-foreground"
            >
              {submitting ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  Saving...
                </>
              ) : (
                isEditMode ? 'Save Changes' : 'Create Listing'
              )}
            </Button>
          </div>
        </form>
      </main>

      {carouselOpen && watchImages.length > 0 && (
        <div className="fixed inset-0 z-50 bg-background/90 backdrop-blur-md flex items-center justify-center p-4 md:p-12">
          <button
            type="button"
            onClick={() => setCarouselOpen(false)}
            className="absolute top-6 right-6 z-50 p-3 bg-card border border-border hover:bg-muted text-foreground rounded-full shadow-md transition-colors cursor-pointer"
          >
            <X className="w-6 h-6" />
          </button>

          <div className="relative w-full h-full flex flex-col items-center justify-center max-w-6xl">
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation()
                prevImage()
              }}
              className="absolute left-0 z-50 p-4 bg-card/80 hover:bg-card border border-border text-foreground rounded-full shadow-lg transition-colors backdrop-blur-sm -translate-x-2 md:-translate-x-6 cursor-pointer"
            >
              <ChevronLeft className="w-8 h-8" />
            </button>

            <img
              src={watchImages[currentImageIndex]?.url}
              alt={`Gallery Image ${currentImageIndex + 1}`}
              className="max-w-full max-h-[85vh] object-contain drop-shadow-2xl rounded-lg"
              onClick={(e) => e.stopPropagation()}
            />

            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation()
                nextImage()
              }}
              className="absolute right-0 z-50 p-4 bg-card/80 hover:bg-card border border-border text-foreground rounded-full shadow-lg transition-colors backdrop-blur-sm translate-x-2 md:translate-x-6 cursor-pointer"
            >
              <ChevronRight className="w-8 h-8" />
            </button>

            <div className="absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-6 md:translate-y-10 px-5 py-2.5 bg-card border border-border rounded-full text-sm font-semibold shadow-md">
              {currentImageIndex + 1} / {watchImages.length}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
