import React, { useEffect, useState, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import { UploadCloud, X, Loader2, Image as ImageIcon, ChevronLeft, ChevronRight } from 'lucide-react';
import { Button } from '../components/ui/button';
import { addEditService } from '../services/addEditService';
import { Listing } from '../services/listingService';

const listingSchema = z.object({
  title: z.string().min(1, 'Title is required'),
  category: z.string().min(1, 'Category is required'),
  price: z.number({ invalid_type_error: "Price must be a number" }).min(0, 'Price must be positive'),
  condition: z.string().min(1, 'Condition is required'),
  location: z.string().min(1, 'Location is required'),
  description: z.string().min(10, 'Description must be at least 10 characters'),
  images: z.array(z.string()).min(1, 'At least one image is required'),
});

type ListingFormData = z.infer<typeof listingSchema>;

export default function AddEditListing() {
  const { id } = useParams();
  const navigate = useNavigate();
  const isEditMode = !!id;
  const [loading, setLoading] = useState(isEditMode);
  const [submitting, setSubmitting] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [carouselOpen, setCarouselOpen] = useState(false);
  const [currentImageIndex, setCurrentImageIndex] = useState(0);

  const {
    register,
    handleSubmit,
    control,
    setValue,
    watch,
    formState: { errors },
  } = useForm<ListingFormData>({
    resolver: zodResolver(listingSchema),
    defaultValues: {
      title: '',
      category: '',
      price: undefined,
      condition: '',
      location: '',
      description: '',
      images: [],
    },
  });

  const watchImages = watch('images');

  useEffect(() => {
    if (isEditMode && id) {
      addEditService.getListingById(id)
        .then((data) => {
          setValue('title', data.title);
          setValue('category', data.category);
          setValue('price', data.price);
          setValue('condition', data.condition);
          setValue('location', data.location);
          setValue('description', data.description);
          setValue('images', data.images);
          setLoading(false);
        })
        .catch(() => {
          navigate('/'); // Redirect if not found
        });
    }
  }, [id, isEditMode, setValue, navigate]);

  const onSubmit = async (data: ListingFormData) => {
    setSubmitting(true);
    try {
      if (isEditMode && id) {
        await addEditService.updateListing(id, data);
        navigate(`/${id}`);
      } else {
        const newListing = await addEditService.createListing(data);
        navigate(`/${newListing.id}`);
      }
    } catch (error) {
      console.error('Failed to save listing', error);
      setSubmitting(false);
    }
  };

  const handleImageUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files.length > 0) {
      const newImages = Array.from(e.target.files).map((file) => URL.createObjectURL(file));
      setValue('images', [...watchImages, ...newImages], { shouldValidate: true });
    }
  };

  const removeImage = (indexToRemove: number) => {
    setValue(
      'images',
      watchImages.filter((_, index) => index !== indexToRemove),
      { shouldValidate: true }
    );
  };

  const openCarousel = (index: number) => {
    setCurrentImageIndex(index);
    setCarouselOpen(true);
  };

  const nextImage = () => {
    setCurrentImageIndex((prev) => (prev + 1) % watchImages.length);
  };

  const prevImage = () => {
    setCurrentImageIndex((prev) => (prev - 1 + watchImages.length) % watchImages.length);
  };

  if (loading) {
    return (
      <div className="min-h-screen bg-background text-foreground flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    );
  }

  const inputClassName = "flex h-12 w-full rounded-md border border-input bg-background px-4 py-2 text-base ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:border-primary disabled:cursor-not-allowed disabled:opacity-50 transition-colors";
  const labelClassName = "block text-sm font-semibold text-foreground mb-2";
  const errorClassName = "text-sm text-destructive mt-1 font-medium";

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
          {/* Images Section */}
          <div className="space-y-4 bg-card p-6 rounded-xl border border-border">
            <h2 className="text-xl font-serif font-bold text-foreground flex items-center gap-2">
              <ImageIcon className="w-5 h-5 text-primary" /> Product Images
            </h2>
            <p className="text-sm text-muted-foreground">Add at least one image to show off your product.</p>

            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-4">
              {watchImages.map((img, idx) => (
                <div key={idx} className="relative aspect-square rounded-lg overflow-hidden border border-border group cursor-pointer">
                  <img src={img} alt={`Preview ${idx + 1}`} className="w-full h-full object-cover" />
                  <div
                    className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center"
                    onClick={() => openCarousel(idx)}
                  >
                    <button
                      type="button"
                      onClick={(e) => { e.stopPropagation(); removeImage(idx); }}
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
            {/* Left Column */}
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
                <label htmlFor="category" className={labelClassName}>Category</label>
                <input
                  id="category"
                  type="text"
                  placeholder="e.g. Antiques, Electronics"
                  className={inputClassName}
                  {...register('category')}
                />
                {errors.category && <p className={errorClassName}>{errors.category.message}</p>}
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
                  <select
                    id="condition"
                    className={inputClassName}
                    {...register('condition')}
                  >
                    <option value="">Select...</option>
                    <option value="New">New</option>
                    <option value="Like New">Like New</option>
                    <option value="Excellent Condition">Excellent Condition</option>
                    <option value="Good">Good</option>
                    <option value="Fair">Fair</option>
                  </select>
                  {errors.condition && <p className={errorClassName}>{errors.condition.message}</p>}
                </div>
              </div>
            </div>

            {/* Right Column */}
            <div className="space-y-6">
              <div>
                <label htmlFor="location" className={labelClassName}>Location</label>
                <input
                  id="location"
                  type="text"
                  placeholder="e.g. Portland, OR"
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

      {/* Carousel Modal */}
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
              onClick={(e) => { e.stopPropagation(); prevImage(); }}
              className="absolute left-0 z-50 p-4 bg-card/80 hover:bg-card border border-border text-foreground rounded-full shadow-lg transition-colors backdrop-blur-sm -translate-x-2 md:-translate-x-6 cursor-pointer"
            >
              <ChevronLeft className="w-8 h-8" />
            </button>

            <img
              src={watchImages[currentImageIndex]}
              alt={`Gallery Image ${currentImageIndex + 1}`}
              className="max-w-full max-h-[85vh] object-contain drop-shadow-2xl rounded-lg"
              onClick={(e) => e.stopPropagation()}
            />

            <button
              type="button"
              onClick={(e) => { e.stopPropagation(); nextImage(); }}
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
  );
}
