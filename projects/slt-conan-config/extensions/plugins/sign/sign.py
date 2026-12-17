###############################################################################
# @file
# @brief Provide placeholder signing and verification hooks for Conan packages.
###############################################################################
# # License
# <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
###############################################################################
#
# SPDX-License-Identifier: LicenseRef-MSLA
#
# The licensor of this software is Silicon Laboratories Inc. Your use of this
# software is governed by the terms of the Silicon Labs Master Software License
# Agreement (MSLA) available at
# www.silabs.com/about-us/legal/master-software-license-agreement
# By installing, copying or otherwise using this software, you agree to the
# terms of the MSLA.
#
###############################################################################

import os
from hashlib import sha256

#import ecdsa
try:
    from conans.model.recipe_ref import RecipeReference
except ImportError:
    from conan.model.recipe_ref import RecipeReference



def sign(
    ref: RecipeReference,
    artifacts_folder: str,
    signature_folder: str,
    **kwargs: dict,
) -> None:
    print(f"Signing isn't yet implemented for {ref}....")

    # hash_list_path = os.path.join(signature_folder, "hashes.txt")
    # private_key = os.environ.get("SILABS_CONAN_PRIVATE_KEY", None)
    # if not private_key:
    #     raise Exception("Private key not found")
    # # Read the private key
    # with open(private_key, "rb") as file:
    #     private_key = file.read()

    # files = []
    # with open(hash_list_path, "w") as hash_file:
    #     for f in sorted(os.listdir(artifacts_folder)):
    #         file_path = os.path.join(artifacts_folder, f)
    #         if os.path.isfile(file_path):
    #             # Read and hash file content
    #             print(f"Reading file {file_path}")
    #             with open(file_path, "rb") as file:
    #                 file_content = file.read()
    #             file_hash = sha256(file_content).hexdigest()

    #             # Write the file name and its hash to the hash file
    #             hash_file.write(f"{f},{file_hash}\n")
    #             files.append(f)

    # # Sign the hash file
    # with open(hash_list_path, "rb") as file:
    #     hash_file_content = file.read()
    # file_hash = sha256(hash_file_content).digest()

    # signing_key = ecdsa.SigningKey.from_pem(private_key)
    # signature = signing_key.sign(file_hash)

    # # Save the signature
    # signature_path = os.path.join(signature_folder, "signature.asc")
    # with open(signature_path, "wb") as signature_file:
    #     signature_file.write(signature)

    # print(f"Signed OK: {ref}")


def verify(
    ref: RecipeReference,
    artifacts_folder: str,
    signature_folder: str,
    files: dict,
    **kwargs: dict,
) -> None:
    print(f"Verifying isn't yet implemented {ref}...")
    # signature_path = os.path.join(signature_folder, "signature.asc")
    # hashes_list_file = os.path.join(signature_folder, "hashes.txt")
    # public_key_path = os.environ.get("SILABS_CONAN_PUBLIC_KEY", None)

    # # Check if the necessary files and keys exist
    # if not public_key_path:
    #     raise Exception("Public key not found")
    # if not os.path.isfile(signature_path):
    #     raise Exception("Signature file not found")
    # if not os.path.isfile(hashes_list_file):
    #     raise Exception("Hash list file not found")

    # # Read the public key
    # with open(public_key_path, "rb") as file:
    #     public_key = file.read()

    # # Read the content of the signature file content
    # with open(signature_path, "rb") as file:
    #     signature_file_content = file.read()

    # # Read the content of the hashes list file
    # with open(hashes_list_file, "rb") as file:
    #     hashes_list_content = file.read()

    # # Calculate the hash of the hashes list file content
    # hash_list_file_hash = sha256(hashes_list_content).digest()

    # # Verify the signature against the hash of the hash list content
    # public_key = ecdsa.VerifyingKey.from_pem(public_key)
    # try:
    #     public_key.verify(signature_file_content, hash_list_file_hash)
    # except ecdsa.BadSignatureError as bse:
    #     raise Exception("Invalid signature") from bse
    # except ValueError as ve:
    #     raise Exception(f"ValueError: {ve}") from ve

    # def verify_file(file_path: str, file_hash: str) -> None:
    #     # Check if the file exists
    #     if not os.path.isfile(file_path):
    #         raise Exception(f"File not found: {file_path}")
    #     with open(file_path, "rb") as file:
    #         file_content = file.read()
    #     # Calculate the file's hash
    #     calculated_hash = sha256(file_content).hexdigest()
    #     # Verify the file's hash
    #     if file_hash != calculated_hash:
    #         raise Exception(f"Invalid hash for {file_path}")

    # # Read and verify each file listed in the hash list
    # with open(hashes_list_file, "r") as file:
    #     for line in file:
    #         f, file_hash = line.strip().split(",")
    #         file_path = os.path.join(artifacts_folder, f)
    #         verify_file(file_path, file_hash)

    # print(f"Verification OK for {ref}")
