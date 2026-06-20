import { Routes, Route } from "react-router-dom";
import ListingDetails from "./pages/ListingDetails";
import AddEditListing from "./pages/AddEditListing";
import { LandingPage } from "./pages/LandingPage";
import MyListings from "./pages/MyListings";
import type { ShellProps } from "./lib/shellAuth";
import Favorites from "./pages/Favorites";
import SellerProfile from "./pages/SellerProfile";
import { Toaster } from "./components/ui/sonner";
interface AppProps {
  shellProps?: ShellProps;
}

function App({ shellProps }: AppProps) {
  return (
    <>
      <Routes>
        <Route path="/" element={<LandingPage shellProps={shellProps} />} />

        <Route
          path="/my-listings"
          element={<MyListings shellProps={shellProps} />}
        />
        <Route
          path="/favorites"
          element={<Favorites shellProps={shellProps} />}
        />

        <Route
          path="/add"
          element={<AddEditListing shellProps={shellProps} />}
        />
        <Route
          path="/edit/:id"
          element={<AddEditListing shellProps={shellProps} />}
        />

        {/* IMPORTANT: make listing details explicit */}
        <Route path="/listing/:id" element={<ListingDetails />} />
      </Routes>
      <Toaster theme="light" />
    </>
  );
}

export default App;
