"""Remove duplicate seed image variants.

Revision ID: d2f4b7a1c9e0
Revises: c663238898bd
Create Date: 2026-07-13

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa


revision: str = "d2f4b7a1c9e0"
down_revision: Union[str, Sequence[str], None] = "c663238898bd"
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
    op.execute(
        sa.text(
            """
            DELETE FROM images
            WHERE url LIKE '%?alt=1'
              AND EXISTS (
                  SELECT 1
                  FROM images AS original
                  WHERE original.listing_id = images.listing_id
                    AND original.url = substr(images.url, 1, length(images.url) - 6)
              )
            """
        )
    )


def downgrade() -> None:
    # The removed rows were duplicate seed variants and cannot be restored safely.
    pass
