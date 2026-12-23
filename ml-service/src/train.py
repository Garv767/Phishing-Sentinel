"""Train the Phishing Sentinel Balanced Random Forest classifier.

Usage (run from the ml-service directory):

    python src/train.py \
        --features datasets/extracted_features_v2.csv \
        --out models/phishing_sentinel_model_v2.pkl

The features CSV must contain a `label` column (1 = phishing, 0 = legitimate)
plus the 16 feature columns produced by preprocess.py. Paths default to the
repo-relative locations below, so plain `python src/train.py` works out of the
box once a dataset is in place.
"""

import argparse
import os
import time

import joblib
import pandas as pd
from sklearn.ensemble import RandomForestClassifier
from sklearn.metrics import accuracy_score, classification_report
from sklearn.model_selection import train_test_split

# Repo-relative defaults, resolved from this file's location so the script works
# regardless of the current working directory.
BASE_DIR = os.path.dirname(os.path.abspath(__file__))
DEFAULT_FEATURES = os.path.join(BASE_DIR, "..", "extracted_features_v2.csv")
DEFAULT_OUT = os.path.join(BASE_DIR, "..", "models", "phishing_sentinel_model_v2.pkl")


def parse_args():
    parser = argparse.ArgumentParser(description="Train the Phishing Sentinel model.")
    parser.add_argument("--features", default=DEFAULT_FEATURES,
                        help="Path to the extracted-features CSV (must include a 'label' column).")
    parser.add_argument("--out", default=DEFAULT_OUT,
                        help="Path to write the serialized model (.pkl).")
    parser.add_argument("--test-size", type=float, default=0.2,
                        help="Fraction of data held out for evaluation.")
    parser.add_argument("--n-estimators", type=int, default=100,
                        help="Number of trees in the Random Forest.")
    parser.add_argument("--random-state", type=int, default=42)
    return parser.parse_args()


def main():
    args = parse_args()
    start_time = time.time()

    if not os.path.exists(args.features):
        raise SystemExit(
            f"Features CSV not found: {args.features}\n"
            "Place your dataset there or pass --features <path>."
        )

    print(f"Loading features from: {args.features}")
    df = pd.read_csv(args.features)

    if "label" not in df.columns:
        raise SystemExit("Features CSV must contain a 'label' column.")

    X = df.drop("label", axis=1)
    y = df["label"]

    print("Splitting dataset into training and testing sets...")
    X_train, X_test, y_train, y_test = train_test_split(
        X, y, test_size=args.test_size, random_state=args.random_state
    )

    print("Training the Balanced Random Forest Classifier...")
    # class_weight='balanced' weights the minority phishing class more heavily,
    # reducing false negatives (the more dangerous failure mode for a detector).
    clf = RandomForestClassifier(
        n_estimators=args.n_estimators,
        random_state=args.random_state,
        n_jobs=-1,
        class_weight="balanced",
    )
    clf.fit(X_train, y_train)

    print("\n--- Training Complete! ---")
    print("Evaluating model...")
    y_pred = clf.predict(X_test)
    accuracy = accuracy_score(y_test, y_pred) * 100
    print(f"Accuracy: {accuracy:.2f}%\n")
    print(classification_report(y_test, y_pred))

    os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
    print(f"Saving the model to: {args.out}")
    joblib.dump(clf, args.out)

    elapsed_time = (time.time() - start_time) / 60
    print(f"All done! Total execution time: {elapsed_time:.2f} minutes.")


if __name__ == "__main__":
    main()
