{ lib, stdenv, fetchFromGitHub, cmake, ninja, pkg-config, vulkan-headers, vulkan-loader, shaderc, curl, openblas }:

stdenv.mkDerivation {
  pname = "crispasr";
  version = "unstable-2026-12-10";

  src = fetchFromGitHub {
    owner = "CrispStrobe";
    repo = "CrispASR";
    rev = "e6724282395ae8e7eda8739bb8b7761bc11aa8b9";
    fetchSubmodules = true;
    hash = "sha256-yaITg2YH3cJleTBDCqHU4z3tysPkEdd1mLQgk+O3yFk=";
  };

  nativeBuildInputs = [ cmake ninja pkg-config shaderc ];
  buildInputs = [ vulkan-headers vulkan-loader curl openblas ];
  cmakeFlags = [
    "-DGGML_VULKAN=ON"
    "-DGGML_NATIVE=OFF"
    "-DGGML_BLAS=ON"
    "-DGGML_BLAS_VENDOR=OpenBLAS"
    "-DCRISPASR_CURL=ON"
    "-DCRISPASR_BUILD_TESTS=OFF"
    "-DCRISPASR_BUILD_SERVER=OFF"
  ];

  meta = {
    description = "Native speech recognition runtime with Vulkan acceleration";
    homepage = "https://github.com/CrispStrobe/CrispASR";
    license = lib.licenses.mit;
    mainProgram = "crispasr";
    platforms = lib.platforms.linux;
  };
}
