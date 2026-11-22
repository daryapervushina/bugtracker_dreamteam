import { Suspense } from "react";
import { AuthScreen } from "@/features/auth/screen";
import { Loading } from "@/shared/ui";

export default function Page() {
  return (
    <Suspense fallback={<Loading />}>
      <AuthScreen register />
    </Suspense>
  );
}
