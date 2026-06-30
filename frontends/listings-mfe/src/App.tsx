import { Routes, Route, useLocation } from "react-router-dom";
import ListingDetails from "./pages/ListingDetails";
import AddEditListing from "./pages/AddEditListing";
import { LandingPage } from "./pages/LandingPage";
import MyListings from "./pages/MyListings";
import type { ShellProps } from "./lib/shellAuth";
import Favorites from "./pages/Favorites";
import { Toaster } from "./components/ui/sonner";
import SellerProfile from "./pages/SellerProfile";

interface AppProps {
  shellProps?: ShellProps;
}

function App({ shellProps }: AppProps) {
  const location = useLocation();

  return (
    <>
      <Routes key={location.pathname}>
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

        <Route path="/listing/:id" element={<ListingDetails shellProps={shellProps} />} />

        <Route path="/seller/:sellerId" element={<SellerProfile shellProps={shellProps} />} />
      </Routes>

      <Toaster theme="light" />
    </>
  );
}

export default App;
